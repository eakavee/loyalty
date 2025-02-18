from datetime import datetime, timedelta
import uuid
import boto3
from typing import Dict, List, Any, Optional
from dateutil import parser
from os import getenv


class DynamoDBClient:
    """AWS DynamoDB Client for feedback data"""

    def __init__(self):
        session = boto3.Session()
        if getenv("AWS_PROFILE"):
            session = boto3.Session(profile_name=getenv("AWS_PROFILE"))

        aws_region = getenv("AWS_REGION")
        table_name = getenv("DYNAMODB_TABLE_NAME")
        print(f"Connecting to DynamoDB table: {table_name}")
        self.client = session.client("dynamodb", region_name=aws_region)
        self.table_name = table_name

    def _convert_to_dynamo_item(self, item: Dict) -> Dict:
        """Convert Python dict to DynamoDB item format"""
        dynamo_item = {}
        for key, value in item.items():
            if isinstance(value, str):
                dynamo_item[key] = {"S": value}
            elif isinstance(value, bool):  # Add explicit boolean handling
                dynamo_item[key] = {"BOOL": value}
            elif isinstance(value, (int, float)):
                dynamo_item[key] = {"N": str(value)}
            elif isinstance(value, list):
                if value and all(isinstance(x, str) for x in value):
                    dynamo_item[key] = {"L": [{"S": x} for x in value]}
                elif value and all(isinstance(x, dict) for x in value):
                    # Handle list of dictionaries
                    dynamo_item[key] = {
                        "L": [{"M": self._convert_to_dynamo_item(x)} for x in value]
                    }
                else:
                    dynamo_item[key] = {"L": [{"S": str(x)} for x in value]}
            elif isinstance(value, dict):
                dynamo_item[key] = {"M": self._convert_to_dynamo_item(value)}
            elif value is None:
                continue  # Skip null values
        return dynamo_item

    def remove_pattern_keys(self, item: Dict) -> Dict:
        pattern_keys = [
            "pk",
            "sk",
            "gs1pk",
            "gs1sk",
            "gs2pk",
            "gs2sk",
            "gs3pk",
            "gs3sk",
        ]
        return {k: v for k, v in item.items() if k not in pattern_keys}

    def _convert_from_dynamo_item(self, item: Dict) -> Dict:
        """Convert DynamoDB item to Python dict"""
        python_item = {}
        pattern_keys = [
            "pk",
            "sk",
            "gs1pk",
            "gs1sk",
            "gs2pk",
            "gs2sk",
            "gs3pk",
            "gs3sk",
        ]

        for key, value in item.items():
            # Skip pattern keys
            if key in pattern_keys:
                continue
            if "S" in value:
                python_item[key] = value["S"]
            elif "N" in value:
                python_item[key] = float(value["N"])
            elif "BOOL" in value:
                python_item[key] = value["BOOL"]
            elif "SS" in value:
                python_item[key] = value["SS"]
            elif "L" in value:
                # Handle list items
                python_item[key] = [
                    (
                        self._convert_from_dynamo_item(x["M"])
                        if "M" in x
                        else x["S"] if "S" in x else float(x["N"]) if "N" in x else None
                    )
                    for x in value["L"]
                ]
            elif "M" in value:
                python_item[key] = self._convert_from_dynamo_item(value["M"])
        return python_item

    def put_feedback(self, feedback_data: Dict) -> None:
        """Store feedback data in DynamoDB"""
        try:
            feedback_id = feedback_data["feedback_id"]
            oom_location_id = feedback_data["oom_location_id"]
            organization = feedback_data["organization"]
            feedback_start = feedback_data.get("feedback_start")
            customer_id = feedback_data.get("customer_id") or ""
            status = feedback_data["status"]
            feedback_data["pk"] = f"feedback#{feedback_id}"
            feedback_data["sk"] = f"feedback#{feedback_id}"

            if customer_id:
                feedback_data["gs1pk"] = f"customer#{customer_id}"
                feedback_data["gs1sk"] = f"feedback#{feedback_id}"

            if organization:
                feedback_data["gs2pk"] = f"organization#{organization}#{status}"
                feedback_data["gs2sk"] = int(feedback_start)

            feedback_data["gs3pk"] = f"location#{oom_location_id}#{status}"
            feedback_data["gs3sk"] = int(feedback_start)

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
        self,
        location: str,
        startTime: str,
        endTime: str,
        status: Optional[str] = "completed",
    ) -> List[Dict]:
        """Query feedbacks by organization, location and time range"""
        try:
            response = self.client.query(
                TableName=self.table_name,
                IndexName="gsi3",
                KeyConditionExpression="gs3pk = :loc AND gs3sk BETWEEN :start AND :end",
                ExpressionAttributeValues={
                    ":loc": {"S": f"location#{location}#{status}"},
                    ":start": {"N": str(startTime)},
                    ":end": {"N": str(endTime)},
                },
                ScanIndexForward=False,
            )
            return [
                self._convert_from_dynamo_item(item)
                for item in response.get("Items", [])
            ]
        except Exception as e:
            raise Exception(f"Failed to query feedbacks from DynamoDB: {str(e)}")

    def get_feedbacks_by_org(
        self,
        organization: str,
        startTime: str,
        endTime: str,
        status: Optional[str] = "completed",
    ) -> List[Dict]:
        try:
            key_condition_expression = "gs2pk = :org AND gs2sk BETWEEN :start AND :end"
            expression_attribute_values = {
                ":org": {"S": (f"organization#{organization}#{status}")},
                ":start": {"N": str(startTime)},
                ":end": {"N": str(endTime)},
            }

            response = self.client.query(
                TableName=self.table_name,
                IndexName="gsi2",
                KeyConditionExpression=key_condition_expression,
                ExpressionAttributeValues=expression_attribute_values,
                ScanIndexForward=False,
            )
            return [
                self._convert_from_dynamo_item(item)
                for item in response.get("Items", [])
            ]
        except Exception as e:
            raise Exception(f"Failed to get_feedbacks_by_org from DynamoDB: {str(e)}")

    def update_feedback(self, feedback_id: str, updates: Dict) -> Dict:
        """Update feedback data in DynamoDB"""
        try:
            exist_feedback = self.get_feedback(feedback_id)
            if not exist_feedback:
                raise Exception(f"Feedback with ID {feedback_id} not found")

            updated_feedback = {**exist_feedback, **updates}
            # Build update expression
            self.put_feedback(updated_feedback)
            return updated_feedback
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

    def get_setting_location_associations(self, org_id: str) -> List[Dict]:
        """Retrieve feedback settings by org_id from DynamoDB"""
        try:
            response = self.client.query(
                TableName=self.table_name,
                IndexName="gsi1",
                KeyConditionExpression="gs1pk = :orgExp AND begins_with(gs1sk, :locExp)",
                ExpressionAttributeValues={
                    ":orgExp": {"S": f"org#{org_id}#settings"},
                    ":locExp": {"S": "location#"},
                },
            )
            return [
                self._convert_from_dynamo_item(item)
                for item in response.get("Items", [])
            ]
        except Exception as e:
            raise Exception(
                f"Failed to retrieve feedback settings from DynamoDB: {str(e)}"
            )

    def put_setting(self, setting_data: Dict) -> None:
        """Store setting data in DynamoDB"""
        try:
            org_id = setting_data["orgId"]
            setting_data["pk"] = f"org#{org_id}#settings"
            setting_data["sk"] = f"org#{org_id}"
            # Convert to DynamoDB format
            item = self._convert_to_dynamo_item(setting_data)
            # Store in DynamoDB
            self.client.put_item(TableName=self.table_name, Item=item)
        except Exception as e:
            raise Exception(f"Failed to store setting in DynamoDB: {str(e)}")

    def update_location_settings(
        self, org_id: str, locations: List[Dict[str, Any]]
    ) -> None:
        """Update location setting in separated records in DynamoDB"""
        try:
            # Process items in batches of 25 (DynamoDB limit)
            batch_size = 25
            for i in range(0, len(locations), batch_size):
                batch_items = []
                batch = locations[i : i + batch_size]

                for location in batch:
                    location_id = location["id"]
                    location["orgId"] = org_id
                    location["pk"] = f"location#{location_id}#settings"
                    location["sk"] = f"location#{location_id}"
                    location["gs1pk"] = f"org#{org_id}#settings"
                    location["gs1sk"] = f"location#{location_id}"
                    # Convert to DynamoDB format
                    item = self._convert_to_dynamo_item(location)
                    batch_items.append({"PutRequest": {"Item": item}})

                # Execute batch write
                if batch_items:
                    self.client.batch_write_item(
                        RequestItems={self.table_name: batch_items}
                    )

        except Exception as e:
            raise Exception(f"Failed to update location settings in DynamoDB: {str(e)}")

    def get_setting_by_location(self, location_id: str) -> Optional[Dict]:
        """Retrieve feedback settings by location_id from DynamoDB"""
        try:
            response = self.client.get_item(
                TableName=self.table_name,
                Key={
                    "pk": {"S": f"location#{location_id}#settings"},
                    "sk": {"S": f"location#{location_id}"},
                },
            )
            item = response.get("Item")
            return self._convert_from_dynamo_item(item) if item else None
        except Exception as e:
            raise Exception(
                f"Failed to retrieve feedback settings for location from DynamoDB: {str(e)}"
            )

    def create_pending_task(self, task_data: Dict) -> Dict:
        try:
            task_id = str(uuid.uuid4())
            now = datetime.now()
            trigger_after_in_minutes = int(
                (task_data.get("triggerAfterInMinutes") or 15)
            )  # minutes
            required_at_time = (
                now + timedelta(minutes=trigger_after_in_minutes)
            ).timestamp() * 1000
            updated_data = {
                **task_data,
                "requiredAt": int(required_at_time),
                "taskId": task_id,
                "createdAt": int(now.timestamp() * 1000),
            }
            self.put_task(updated_data)
            # Convert to DynamoDB format
            return updated_data
        except Exception as e:
            raise Exception(f"Failed to store feedback in DynamoDB: {str(e)}")

    def put_task(self, task_data: Dict) -> None:
        """Store task data in DynamoDB"""
        try:
            task_id = task_data["taskId"]

            status = task_data["status"]
            location_id = task_data["location"]
            order_id = task_data["orderId"]
            task_data["gs3pk"] = f"tasks#status#{status}"
            task_data["gs3sk"] = int(task_data["requiredAt"])
            task_data["pk"] = f"location#{location_id}#tasks"
            task_data["sk"] = f"task#{task_id}"
            task_data["gs1pk"] = f"order#{order_id}#tasks"
            task_data["gs1sk"] = f"task#{task_id}"
            # Convert to DynamoDB format
            item = self._convert_to_dynamo_item(task_data)

            # Store in DynamoDB
            self.client.put_item(TableName=self.table_name, Item=item)
        except Exception as e:
            raise Exception(f"Failed to store task in DynamoDB: {str(e)}")

    def get_order_tasks(self, order_id: str) -> Dict:
        try:
            response = self.client.query(
                TableName=self.table_name,
                IndexName="gsi1",
                KeyConditionExpression="gs1pk = :orderTask AND begins_with(gs1sk, :gs1sk)",
                ExpressionAttributeValues={
                    ":orderTask": {"S": f"order#{order_id}#tasks"},
                    ":gs1sk": {"S": "task#"},
                },
            )
            return [
                self._convert_from_dynamo_item(item)
                for item in response.get("Items", [])
            ]
        except Exception as e:
            raise Exception(
                f"Failed to retrieve tasks of order from DynamoDB: {str(e)}"
            )

    def get_pending_tasks(self) -> List[Dict]:
        try:
            now = datetime.now().timestamp() * 1000
            print(f"Current timestamp: {now}")
            response = self.client.query(
                TableName=self.table_name,
                IndexName="gsi3",
                KeyConditionExpression="gs3pk = :pk AND gs3sk < :now",
                ExpressionAttributeValues={
                    ":pk": {"S": f"tasks#status#pending"},
                    ":now": {"N": str(now)},
                },
                ScanIndexForward=False,
            )
            return [
                self._convert_from_dynamo_item(item)
                for item in response.get("Items", [])
            ]
        except Exception as e:
            raise Exception(f"Failed to query feedbacks from DynamoDB:{e}")
