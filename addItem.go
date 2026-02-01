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

	input := &dynamodb.PutItemInput{
		TableName: aws.String("2023BCS0197_golang"),
		Item: map[string]*dynamodb.AttributeValue{
			"id": {
				S: aws.String("1"),
			},
			"name": {
				S: aws.String("Rupsika"),
			},
			"age": {
				N: aws.String("21"),
			},
		},
	}

	_, err := svc.PutItem(input)
	if err != nil {
		fmt.Println("Error adding item:", err)
		return
	}

	fmt.Println("✅ Item added successfully using Go")
}
