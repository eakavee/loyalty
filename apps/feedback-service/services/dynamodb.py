import boto3
from typing import Dict, List, Any, Optional
from dateutil import parser


class DynamoDBClient:
    """AWS DynamoDB Client for feedback data"""

    def __init__(self, region: str, table_name: str):
        self.client = boto3.client("dynamodb", region_name=region)
        self.table_name = table_name

    def _convert_to_dynamo_item(self, item: Dict) -> Dict:
        """Convert Python dict to DynamoDB item format"""
        dynamo_item = {}
        for key, value in item.items():
            if isinstance(value, str):
                dynamo_item[key] = {"S": value}
            elif isinstance(value, (int, float)):
                dynamo_item[key] = {"N": str(value)}
            elif isinstance(value, list):
                if value and all(isinstance(x, str) for x in value):
                    dynamo_item[key] = {"SS": value}
                else:
                    dynamo_item[key] = {"L": [{"S": str(x)} for x in value]}
            elif isinstance(value, dict):
                dynamo_item[key] = {"M": self._convert_to_dynamo_item(value)}
            elif value is None:
                continue  # Skip null values
        return dynamo_item

    def _convert_from_dynamo_item(self, item: Dict) -> Dict:
        """Convert DynamoDB item to Python dict"""
        python_item = {}
        for key, value in item.items():
            if "S" in value:
                python_item[key] = value["S"]
            elif "N" in value:
                python_item[key] = float(value["N"])
            elif "SS" in value:
                python_item[key] = value["SS"]
            elif "L" in value:
                python_item[key] = [
                    x["S"] if "S" in x else x["N"] if "N" in x else None
                    for x in value["L"]
                ]
            elif "M" in value:
                python_item[key] = self._convert_from_dynamo_item(value["M"])
        return python_item

    def put_feedback(self, feedback_data: Dict) -> None:
        """Store feedback data in DynamoDB"""
        try:
            feedback_id = feedback_data["feedback_id"]
            order_id = feedback_data["order_id"]
            oom_location_id = feedback_data["oom_location_id"]
            order_time = feedback_data["order_time"]
            organization = feedback_data["organization"]
            date_time_obj = parser.parse(order_time)
            customer_id = feedback_data.get("customer_id") or ""
            status = feedback_data["status"]
            feedback_data["pk"] = f"feedback#{feedback_id}"
            feedback_data["sk"] = f"feedback#{feedback_id}"

            if customer_id:
                feedback_data["gs1pk"] = f"customer#{customer_id}"
                feedback_data["gs1sk"] = f"feedback#{feedback_id}"

            if organization:
                feedback_data["gs2pk"] = f"organization#{organization}#{status}"
                feedback_data["gs2sk"] = int(date_time_obj.timestamp() * 1000)

            feedback_data["gs3pk"] = f"location#{oom_location_id}#{status}"
            feedback_data["gs3sk"] = int(date_time_obj.timestamp() * 1000)

            # Convert to DynamoDB format
            item = self._convert_to_dynamo_item(feedback_data)

            # Store in DynamoDB
            self.client.put_item(TableName=self.table_name, Item=item)
        except Exception as e:
            raise Exception(f"Failed to store feedback in DynamoDB: {str(e)}")

    def get_feedback(self, feedback_id: str) -> Optional[Dict]:
        """Retrieve feedback data from DynamoDB"""
        try:
            response = self.client.get_item(
                TableName=self.table_name,
                Key={
                    "pk": {"S": f"feedback#{feedback_id}"},
                    "sk": {"S": f"feedback#{feedback_id}"},
                },
            )
            item = response.get("Item")
            return self._convert_from_dynamo_item(item) if item else None
        except Exception as e:
            raise Exception(f"Failed to retrieve feedback from DynamoDB: {str(e)}")

    def query_feedbacks_by_location(
        self, location: str, startTime: str, endTime: str
    ) -> List[Dict]:
        """Query feedbacks by organization, location and time range"""
        try:
            response = self.client.query(
                TableName=self.table_name,
                IndexName="gsi3",
                KeyConditionExpression="gs3pk = :loc AND gs3sk BETWEEN :start AND :end",
                ExpressionAttributeValues={
                    ":loc": {"S": f"location#{location}#completed"},
                    ":start": {"N": str(startTime)},
                    ":end": {"N": str(endTime)},
                },
            )
            return [
                self._convert_from_dynamo_item(item)
                for item in response.get("Items", [])
            ]
        except Exception as e:
            raise Exception(f"Failed to query feedbacks from DynamoDB: {str(e)}")

    def query_feedbacks_by_organization(
        self, organization: str, startTime: str, endTime: str
    ) -> List[Dict]:
        try:
            response = self.client.query(
                TableName=self.table_name,
                IndexName="gsi2",
                KeyConditionExpression="gs2pk = :org AND gs2sk BETWEEN :start AND :end",
                ExpressionAttributeValues={
                    ":org": {"S": f"organization#{organization}#completed"},
                    ":start": {"N": str(startTime)},
                    ":end": {"N": str(endTime)},
                },
            )
            return [
                self._convert_from_dynamo_item(item)
                for item in response.get("Items", [])
            ]
        except Exception as e:
            raise Exception(
                f"Failed to query_feedbacks_by_organization from DynamoDB: {str(e)}"
            )

    def update_feedback(self, feedback_id: str, updates: Dict) -> None:
        """Update feedback data in DynamoDB"""
        try:
            exist_feedback = self.get_feedback(feedback_id)
            if not exist_feedback:
                raise Exception(f"Feedback with ID {feedback_id} not found")

            updated_feedback = {**exist_feedback, **updates}
            # Build update expression
            self.put_feedback(updated_feedback)
        except Exception as e:
            raise Exception(f"Failed to update feedback in DynamoDB: {str(e)}")

    def get_setting(self, org_id: str) -> Optional[Dict]:
        """Retrieve feedback settings by org_id from DynamoDB"""
        try:
            response = self.client.get_item(
                TableName=self.table_name,
                Key={
                    "pk": {"S": f"org#{org_id}#settings"},
                    "sk": {"S": f"org#{org_id}"},
                },
            )
            item = response.get("Item")
            return self._convert_from_dynamo_item(item) if item else None
        except Exception as e:
            raise Exception(
                f"Failed to retrieve feedback settings from DynamoDB: {str(e)}"
            )

    def put_setting(self, setting_data: Dict) -> None:
        """Store setting data in DynamoDB"""
        try:
            org_id = setting_data["org_id"]
            setting_data["pk"] = f"org#{org_id}#settings"
            setting_data["sk"] = f"org#{org_id}"
            # Convert to DynamoDB format
            item = self._convert_to_dynamo_item(setting_data)
            # Store in DynamoDB
            self.client.put_item(TableName=self.table_name, Item=item)
        except Exception as e:
            raise Exception(f"Failed to store setting in DynamoDB: {str(e)}")
