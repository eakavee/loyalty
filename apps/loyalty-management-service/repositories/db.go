package repositories

import (
	"context"
	"log"
	"os"

	"github.com/oolio-group/dynago"
)

var db *dynago.Client

func init() {
	ctx := context.Background()

	var err error
	db, err = dynago.NewClient(ctx, dynago.ClientOptions{
		TableName:        os.Getenv("DYNAMODB_TABLE"),
		Region:           os.Getenv("AWS_REGION"),
		PartitionKeyName: "pk",
		SortKeyName:      "sk",
	})
	if err != nil {
		log.Fatalf("expected table configuration to succeed, got %s", err)
	}
}
