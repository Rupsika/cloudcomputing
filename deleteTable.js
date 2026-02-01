const AWS = require("aws-sdk");
AWS.config.update({ region: "eu-north-1" });

const dynamodb = new AWS.DynamoDB();

dynamodb.deleteTable({
  TableName: "2023BCS0197_nodejs"
}, () => console.log("Table deleted"));
