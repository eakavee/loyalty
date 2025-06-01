package workers

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/repositories"
	"oolio/loyalty-management-service/utils"

	eventstreaming "github.com/oolio-group/pkg/eventstreaming/events"
)

func bulkGetMembersBalance(ctx context.Context, members []models.Member) {
	repo := repositories.GetMemberRepository()
	balances, err := repo.BulkGetMemberBalances(ctx, utils.Map(members, func(member models.Member) string { return member.ID }))
	if err != nil {
		slog.Error("Error getting members' balances", slog.Any("err", err))
		return
	}

	balanceMap := utils.MapBy(balances, func(v models.Balance) string { return v.MemberId })
	for i := 0; i < len(members); i++ {
		member := &members[i]
		balance := balanceMap[member.ID]
		member.Balance = &balance
	}
}

func bulkGetMembersGroup(ctx context.Context, members []models.Member, orgID string) {
	repo := repositories.GetMemberGroupRepository()
	memberIds := utils.Map(members, func(member models.Member) string {
		return member.ID
	})

	memberToGroupNames, err := repo.BulkGetMemberGroupNames(ctx, orgID, memberIds)
	if err != nil {
		slog.Error("Error getting members' groups", slog.Any("err", err))
		return
	}

	for i := 0; i < len(members); i++ {
		member := &members[i]
		if groupNames, exists := memberToGroupNames[member.ID]; exists {
			member.GroupIds = &groupNames
		}
	}
}

func CustomerExportWorker(ctx context.Context, event eventstreaming.EventEnvelope) error {
	var exportEvent models.ExportEvent
	if err := json.Unmarshal([]byte(event.EventData), &exportEvent); err != nil {
		slog.Error("Could not unmarshal export event data", "error", err)
		return err
	}

	exportJobRepo := repositories.GetExportJobRepository()
	job, err := exportJobRepo.GetExportJob(ctx, exportEvent.OrganizationId, exportEvent.JobID)
	if err != nil {
		slog.Error("Failed to get export job", "error", err)
		return err
	}

	job.Status = models.ExportJobStatusProcessing
	if err := exportJobRepo.UpdateExportJob(ctx, job); err != nil {
		slog.Error("Failed to update job status to processing", "error", err)
	}

	// Prepare group filter
	var groupMemberIds map[string]bool
	if exportEvent.Groups != nil && len(*exportEvent.Groups) > 0 {
		groupMemberIds = make(map[string]bool)
		memberGroupRepo := repositories.GetMemberGroupRepository()

		for _, groupId := range *exportEvent.Groups {
			memberIds, err := memberGroupRepo.GetMemberIDsForGroup(ctx, groupId)
			if err != nil {
				slog.Error("Failed to get member IDs for group", "groupId", groupId, "error", err)
				continue
			}
			for _, id := range memberIds {
				groupMemberIds[id] = true
			}
		}
	}

	// Generate CSV with pagination
	csvData, totalCount, err := generatePaginatedCSV(ctx, exportEvent, groupMemberIds)
	if err != nil {
		slog.Error("Failed to generate CSV", "error", err)
		job.Status = models.ExportJobStatusFailed
		exportJobRepo.UpdateExportJob(ctx, job)
		return err
	}

	// Upload to S3
	fileName := fmt.Sprintf("exports/%s/members_%s.csv", exportEvent.OrganizationId, exportEvent.JobID)
	fileUrl, err := utils.UploadRawToS3(ctx, fileName, bytes.NewReader(csvData), "text/csv")
	if err != nil {
		slog.Error("Failed to upload to S3", "error", err)
		job.Status = models.ExportJobStatusFailed
		exportJobRepo.UpdateExportJob(ctx, job)
		return err
	}

	// Update job completion
	job.Status = models.ExportJobStatusCompleted
	job.FileURL = &fileName
	completedAt := time.Now().UnixMilli()
	job.CompletedAt = &completedAt

	if err := exportJobRepo.UpdateExportJob(ctx, job); err != nil {
		slog.Error("Failed to update job status to completed", "error", err)
		return err
	}

	slog.Info("Export completed successfully",
		"orgId", exportEvent.OrganizationId,
		"jobId", exportEvent.JobID,
		"fileUrl", fileUrl,
		"memberCount", totalCount)

	return nil
}

func generatePaginatedCSV(ctx context.Context, exportEvent models.ExportEvent, groupMemberIds map[string]bool) ([]byte, int, error) {
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)

	headers := []string{
		"Code",
		"First Name",
		"Last Name",
		"Email",
		"Phone",
		"Status",
		"Enrolled",
		"Enrolled At",
		"Enrolled Through",
		"Available Balance",
		"Lifetime Balance",
		"Groups",
		"Marketing Subscriber",
		"Created At",
		"External ID",
	}

	if err := writer.Write(headers); err != nil {
		return nil, 0, fmt.Errorf("failed to write CSV headers: %w", err)
	}

	memberRepo := repositories.GetMemberRepository()
	customerType := exportEvent.CustomerType
	var customerTypeValue string
	if customerType != nil {
		customerTypeValue = *customerType
	} else {
		customerTypeValue = "ALL"
	}

	cursor := ""
	batchSize := int32(100)
	totalProcessed := 0

	for {
		page, err := memberRepo.GetFilteredMembersPage(ctx, exportEvent.OrganizationId, customerTypeValue,
			exportEvent.MarketingSubscriber, exportEvent.EnrollmentSource, cursor, batchSize)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to fetch members page: %w", err)
		}

		if len(page.Items) == 0 {
			break
		}

		// Filter by groups if needed
		var membersToProcess []models.Member
		if groupMemberIds != nil {
			for _, member := range page.Items {
				if groupMemberIds[member.ID] {
					membersToProcess = append(membersToProcess, member)
				}
			}
		} else {
			membersToProcess = page.Items
		}

		if len(membersToProcess) > 0 {
			// Enrich with balances and groups
			bulkGetMembersBalance(ctx, membersToProcess)
			bulkGetMembersGroup(ctx, membersToProcess, exportEvent.OrganizationId)

			// Write to CSV
			for _, member := range membersToProcess {
				if err := writeMemberRow(writer, member); err != nil {
					return nil, 0, fmt.Errorf("failed to write member row: %w", err)
				}
			}

			totalProcessed += len(membersToProcess)
		}

		if page.NextCursor == "" {
			break
		}
		cursor = page.NextCursor
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, 0, fmt.Errorf("CSV writer error: %w", err)
	}

	return buf.Bytes(), totalProcessed, nil
}

func writeMemberRow(writer *csv.Writer, member models.Member) error {
	availableBalance := "0"
	lifetimeBalance := "0"

	if member.Balance != nil {
		availableBalance = fmt.Sprintf("%d", member.Balance.AvailableBalance)
		lifetimeBalance = fmt.Sprintf("%d", member.Balance.LifeTimeBalance)
	}

	enrolledAt := ""
	if member.EnrolledAt != nil {
		enrolledAt = time.UnixMilli(*member.EnrolledAt).Format(time.RFC3339)
	}

	groups := ""
	if member.GroupIds != nil && len(*member.GroupIds) > 0 {
		groups = strings.Join(*member.GroupIds, ", ")
	}

	marketingSubscriber := "No"
	if member.Preferences != nil && member.Preferences.MarketingEmails != nil && *member.Preferences.MarketingEmails {
		marketingSubscriber = "Yes"
	}

	enrollmentSource := ""
	if member.EnrolledThrough != "" {
		enrollmentSource = member.EnrolledThrough
	}

	row := []string{
		member.Code,
		member.FirstName,
		member.LastName,
		member.Email,
		member.Phone,
		string(member.Status),
		fmt.Sprintf("%v", member.Enrolled),
		enrolledAt,
		enrollmentSource,
		availableBalance,
		lifetimeBalance,
		groups,
		marketingSubscriber,
		time.UnixMilli(member.CreatedAt).Format(time.RFC3339),
		member.ExternalId,
	}

	return writer.Write(row)
}
