const AWS = require("aws-sdk");

AWS.config.update({ region: "eu-north-1" });

const dynamodb = new AWS.DynamoDB();

const params = {
  TableName: "2023BCS0197_nodejs",
  KeySchema: [
    { AttributeName: "id", KeyType: "HASH" }
  ],
  AttributeDefinitions: [
    { AttributeName: "id", AttributeType: "S" }
  ],
  ProvisionedThroughput: {
    ReadCapacityUnits: 5,
    WriteCapacityUnits: 5
  }
};

dynamodb.createTable(params, (err, data) => {
  if (err) {
    console.log("Error creating table:", err);
  } else {
    console.log("✅ Table created successfully");
  }
});
