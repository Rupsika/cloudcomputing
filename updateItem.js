const AWS = require("aws-sdk");
AWS.config.update({ region: "eu-north-1" });

const docClient = new AWS.DynamoDB.DocumentClient();

docClient.update({
  TableName: "2023BCS0197_nodejs",
  Key: { id: "1" },
  UpdateExpression: "SET age = :a",
  ExpressionAttributeValues: {
    ":a": 22
  }
}, () => console.log("Field updated"));
