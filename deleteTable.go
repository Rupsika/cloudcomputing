package main

import (
	"fmt"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/dynamodb"
)

func main() {
	sess := session.Must(session.NewSession(&aws.Config{
		Region: aws.String("eu-north-1"),
	}))

	svc := dynamodb.New(sess)

	_, err := svc.DeleteTable(&dynamodb.DeleteTableInput{
		TableName: aws.String("2023BCS0197_golang"),
	})

	if err != nil {
		fmt.Println("Error deleting table:", err)
		return
	}

	fmt.Println("✅ Table deleted successfully using Go")
}
