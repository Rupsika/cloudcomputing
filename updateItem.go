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

	input := &dynamodb.UpdateItemInput{
		TableName: aws.String("2023BCS0197_golang"),
		Key: map[string]*dynamodb.AttributeValue{
			"id": {
				S: aws.String("1"),
			},
		},
		UpdateExpression: aws.String("SET age = :a"),
		ExpressionAttributeValues: map[string]*dynamodb.AttributeValue{
			":a": {
				N: aws.String("22"),
			},
		},
	}

	_, err := svc.UpdateItem(input)
	if err != nil {
		fmt.Println("Error updating item:", err)
		return
	}

	fmt.Println("✅ Field updated successfully using Go")
}
