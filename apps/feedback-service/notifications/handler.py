import os
from services.dynamodb import DynamoDBClient
from datetime import datetime
from typing import Dict, Any
from notifications.send_email import send_feedback_email
from notifications.send_sms import send_feedback_sms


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
                    actionType = action.get("type")
                    isProcessed = action.get("processed")
                    retried = action.get("retried") or 0
                    if isProcessed:
                        continue  # Skip already processed actions
                    if retried > 3:
                        print(
                            f"Max retries reached for order {order_id} for {actionType}"
                        )
                        continue
                    processSuccessful = False
                    if actionType == "send_feedback_email":
                        action_data = action.get("data")
                        processSuccessful = send_feedback_email(action_data)

                    if actionType == "send_feedback_sms":
                        action_data = action.get("data")
                        processSuccessful = send_feedback_sms(action_data)

                    action["processed"] = processSuccessful
                    if not processSuccessful:
                        action["retried"] = (
                            action["retried"] + 1 if "retried" in action else 1
                        )
                        print(f"Failed to {actionType} for order {order_id}")

                # Check if all actions were successful
                success = all(action.get("processed") for action in actions)
                if success:
                    # Update task status
                    task["status"] = "completed"
                    task["completedAt"] = datetime.now().timestamp() * 1000
                    print(f"Successfully sent email for order {order_id}")

                dynamodb_client.put_task(task)

            except Exception as e:
                print(f"Error processing task for order {order_id}: {str(e)}")
                continue

    except Exception as e:
        print(f"Error in feedback notification job: {str(e)}")
        raise
