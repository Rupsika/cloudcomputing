const AWS = require("aws-sdk");
AWS.config.update({ region: "eu-north-1" });

const docClient = new AWS.DynamoDB.DocumentClient();

docClient.put({
  TableName: "2023BCS0197_nodejs",
  Item: {
    id: "1",
    name: "Rupsika",
    age: 21
  }
}, () => console.log("Item added"));
