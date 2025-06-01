package utils

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

var s3Client *s3.Client
var STORAGE_BUCKET string
var DATA_LAKE_BUCKET string
var BUCKET_REGION string

func init() {
	STORAGE_BUCKET = os.Getenv("STORAGE_BUCKET")
	DATA_LAKE_BUCKET = os.Getenv("DATA_LAKE_BUCKET")
	config, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		log.Fatal("Failed to initialize S3 client", err)
	}
	BUCKET_REGION = config.Region

	s3Client = s3.NewFromConfig(config)
}

func getObjectUrl(path string) string {
	return fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s", STORAGE_BUCKET, BUCKET_REGION, path)
}

func UploadToS3(ctx context.Context, path string, base64DataUrl string, isPublic bool) (string, error) {
	typeReg := regexp.MustCompile(`^data:(\w+?/?\w+?);base64,(.+)`)
	// get data type from url
	contentType := typeReg.ReplaceAllString(base64DataUrl, "$1")
	// get base64 content
	content := typeReg.ReplaceAllString(base64DataUrl, "$2")
	decode, _ := base64.StdEncoding.DecodeString(content)
	obj := bytes.NewReader(decode)
	// detect and append file extension to object key
	extensionReg := regexp.MustCompile(`\w+?/(\w+)`)
	extension := extensionReg.ReplaceAllString(contentType, "$1")
	pathWithExtension := fmt.Sprintf("%s.%s", path, extension)
	putReq := &s3.PutObjectInput{Bucket: &STORAGE_BUCKET, Key: &pathWithExtension, Body: obj, ContentType: &contentType}
	if isPublic {
		putReq.ACL = types.ObjectCannedACLPublicRead
	}
	_, err := s3Client.PutObject(ctx, putReq)
	if err != nil {
		return "", err
	}
	return getObjectUrl(pathWithExtension), nil
}

func UploadToDataLake(ctx context.Context, path string, data interface{}) error {
	jsonBytes, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}

	reader := bytes.NewReader(jsonBytes)

	if !strings.HasSuffix(path, ".json") {
		path = path + ".json"
	}

	// Prepare upload input
	putReq := &s3.PutObjectInput{
		Bucket:      &DATA_LAKE_BUCKET,
		Key:         &path,
		Body:        reader,
		ContentType: aws.String("application/json"),
	}

	_, err = s3Client.PutObject(ctx, putReq)
	if err != nil {
		return fmt.Errorf("failed to upload to S3: %w", err)
	}

	return nil
}

func UploadRawToS3(ctx context.Context, path string, reader *bytes.Reader, contentType string) (string, error) {
	putReq := &s3.PutObjectInput{
		Bucket:      &STORAGE_BUCKET,
		Key:         &path,
		Body:        reader,
		ContentType: &contentType,
	}

	_, err := s3Client.PutObject(ctx, putReq)
	if err != nil {
		return "", fmt.Errorf("failed to upload to S3: %w", err)
	}

	return getObjectUrl(path), nil
}

func GeneratePresignedURL(key string) (string, error) {
	presignClient := s3.NewPresignClient(s3Client)

	request, err := presignClient.PresignGetObject(context.TODO(), &s3.GetObjectInput{
		Bucket: aws.String(STORAGE_BUCKET),
		Key:    aws.String(key),
	}, func(opts *s3.PresignOptions) {
		opts.Expires = 24 * time.Hour // URL valid for 24 hours
	})

	if err != nil {
		return "", fmt.Errorf("failed to generate presigned URL: %w", err)
	}

	return request.URL, nil
}
