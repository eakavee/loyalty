import os
from services.dynamodb import DynamoDBClient
from datetime import datetime
from typing import Dict, Any
from notifications.send_email import send_feedback_email


def handle_feedback_task():
    try:
        print("Starting feedback notification job...")
        # Initialize clients
        dynamodb_client = DynamoDBClient()

        # Get pending tasks
        pending_tasks = dynamodb_client.get_pending_tasks()
        print(f"Found {len(pending_tasks)} pending tasks")

        if len(pending_tasks) == 0:
            print("No pending tasks to process")
            return

        for task in pending_tasks:
            try:
                order_id = task.get("orderId")
                print(f"Processing order: {order_id}")
                actions = task.get("actions") or []
                for action in actions:
                    if action.get("type") == "send_feedback_email":
                        action_data = action.get("data")
                        success = send_feedback_email(action_data)
                        action["success"] = success

                # Check if all actions were successful
                success = all(action.get("success") for action in actions)
                if success:
                    # Update task status
                    task["status"] = "completed"
                    task["completedAt"] = datetime.now().timestamp() * 1000
                    dynamodb_client.put_task(task)
                    print(f"Successfully sent email for order {order_id}")
                else:
                    print(f"Failed to send email for order {order_id}")

            except Exception as e:
                print(f"Error processing task for order {order_id}: {str(e)}")
                continue

    except Exception as e:
        print(f"Error in feedback notification job: {str(e)}")
        raise
