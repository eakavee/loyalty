import logging
import traceback
from flask import Flask, request, jsonify, g as app_ctx, current_app
from datetime import datetime
from dotenv import load_dotenv
import os
import time
from time import perf_counter
from error_routes import error_handlers
from services.bedrock import BedrockClient
from services.oom import OomClient
from services.dynamodb import DynamoDBClient
from services.feedback import FeedbackService
from services.s3 import S3Client
from notifications.handler import handle_feedback_task
import click
import sys

# Load environment variables
load_dotenv()


class Config:
    """Application configuration"""

    AWS_REGION = os.getenv("AWS_REGION")
    FEEDBACK_MODEL_ID = os.getenv("FEEDBACK_MODEL_ID")
    # DynamoDB Configuration
    S3_BUCKET_NAME = os.getenv("S3_BUCKET_NAME")


def create_app():
    """Application Factory"""
    app = Flask(__name__)
    error_handlers(app)

    # Initialize clients
    oom_client = OomClient()
    bedrock_client = BedrockClient(
        Config.AWS_REGION,
        Config.FEEDBACK_MODEL_ID,
    )
    dynamodb_client = DynamoDBClient()
    s3_client = S3Client(Config.AWS_REGION)

    # Initialize service with DynamoDB client
    feedback_service = FeedbackService(oom_client, bedrock_client, dynamodb_client)

    @app.before_request
    def logging_before():
        # Store the start time for the request
        app_ctx.start_time = perf_counter()

    @app.after_request
    def logging_after(response):
        # Get total time in milliseconds
        total_time = perf_counter() - app_ctx.start_time
        time_in_ms = int(total_time * 1000)
        # Log the time taken for the endpoint
        app.logger.info(
            "%s %sms [%s] %s %s",
            request.method,
            time_in_ms,
            request.remote_addr,
            request.full_path,
            response.status,
        )
        return response

    if __name__ != "__main__":
        gunicorn_logger = logging.getLogger("gunicorn.error")
        # Create a custom formatter that includes the request ID
        formatter = logging.Formatter(
            "%(asctime)s - %(name)s - %(levelname)s - %(message)s"
        )

        # Create a RequestID filter to attach request_id to log records

        # Add the custom formatter and request_id filter to each handler
        for handler in gunicorn_logger.handlers:
            handler.setFormatter(formatter)
        app.logger.handlers = gunicorn_logger.handlers
        app.logger.setLevel(logging.INFO)

    else:
        logging.basicConfig(
            level=logging.INFO,
            format="%(asctime)s %(levelname)s: %(message)s [in %(pathname)s:%(lineno)d]",  # Log format
        )

    # Route handlers
    @app.route("/order/<order_id>/start", methods=["POST"])
    def start_feedback_session(order_id):
        try:
            current_app.logger.info(f"start chat for order_id {order_id}")
            feedback = feedback_service.start_session(order_id)
            organization = feedback.get("organization")
            setting = dynamodb_client.get_setting(organization)
            feedback["logo_url"] = setting.get("logo_url") if setting else ""
            return jsonify(feedback), 200
        except Exception as e:
            current_app.logger.error(traceback.format_exc())
            current_app.logger.error(
                f"error in start chat for order_id {order_id} error: {str(e)}"
            )
            return jsonify({"error": str(e)}), 500

    @app.route("/order/<order_id>/chat", methods=["POST"])
    def chat_with_agent(order_id):
        try:
            data = request.get_json()
            return feedback_service.process_chat(
                order_id,
                data.get("choices", []),
                data.get("flow"),
                data.get("ignorePositiveSelection", False),
            )
        except Exception as e:
            current_app.logger.error(
                f"error in chat for order_id {order_id} - error: {str(traceback.format_exc())}"
            )
            current_app.logger.error(traceback.format_exc())
            return jsonify({"error": str(e)}), 500

    @app.route("/order/<order_id>/review", methods=["POST"])
    def suggest_feedback_reviews(order_id):
        try:
            data = request.get_json()
            return feedback_service.suggest_reviews(order_id, data.get("choices", []))
        except Exception as e:
            current_app.logger.error(
                f"error in review for order_id {order_id} - error: {str(e)}"
            )
            current_app.logger.error(traceback.format_exc())
            return jsonify({"error": str(e)}), 500

    @app.route("/order/<order_id>/finish", methods=["POST"])
    def end_feedback_session(order_id):
        try:
            data = request.get_json()
            return feedback_service.end_session(order_id, data.get("feedback_text"))
        except Exception as e:
            current_app.logger.error(
                f"error in end chat for order_id {order_id} - error: {str(e)}"
            )
            return jsonify({"error": str(e)}), 500

    @app.route("/feedbacks", methods=["POST"])
    def get_feedbacks():
        try:
            data = request.get_json()
            return feedback_service.get_feedbacks(data)
        except Exception as e:
            current_app.logger.error(f"error in get feedbacks - error: {str(e)}")
            return jsonify({"error": str(e)}), 500

    @app.route("/summaries", methods=["POST"])
    def get_feedback_summary():
        try:
            data = request.get_json()
            return jsonify(feedback_service.get_feedback_summaries(data))
        except Exception as e:
            current_app.logger.error(
                f"error in get feedback summaries - error: {str(e)}"
            )
            return jsonify({"error": str(e)}), 500

    @app.route("/order/<order_id>", methods=["GET"])
    def get_feedback_state(order_id):
        try:
            app.logger.info(f"getting feedback state order_id {order_id}")
            if not order_id:
                return jsonify({"error": "order_id is required"}), 400

            feedback = dynamodb_client.get_feedback(order_id)

            if not feedback:
                print("feedback not found")
                # return basic data of store
                order_details = oom_client.get_order(order_id)
                oom_location_details = oom_client.get_location(
                    order_details["posLocationId"]
                )
                return (
                    jsonify(
                        {
                            "order_id": order_id,
                            "pos_location_id": order_details["posLocationId"],
                            "oom_location_name": oom_location_details["name"],
                            "oom_location_id": oom_location_details["id"],
                            "status": "not_started",
                        }
                    ),
                    200,
                )

            return jsonify(feedback)

        except Exception as e:
            app.logger.error(
                f"error in get feedback state for order_id {order_id} - error: {str(e)}"
            )
            return jsonify({"error": str(e)}), 500

    @app.route("/health", methods=["GET"])
    def health_check():
        return jsonify({"status": "healthy"}), 200

    @app.route("/organization/<org_id>/setting", methods=["POST"])
    def update_settings(org_id):
        try:
            data = request.get_json()
            action_type = data.get("actionType")
            existing_setting = dynamodb_client.get_setting(org_id)
            if action_type == "notification_state_change":
                notification_enabled = data.get("notificationEnabled")
                existing_setting["notificationEnabled"] = notification_enabled
                dynamodb_client.put_setting(existing_setting)
                return (
                    jsonify({"message": "Notification setting updated successfully"}),
                    200,
                )

            image_data = data.get("imageData")
            logoNameInput = data.get("logoName")
            notificationEnabled = data.get("notificationEnabled")
            locations = data.get("locations")
            smsEnabled = data.get("smsEnabled")
            emailEnabled = data.get("emailEnabled")

            logo_url = existing_setting.get("logoUrl") if existing_setting else ""
            if image_data:
                # Upload the image to S3
                image_key = f"logos/{org_id}"
                logo_url = s3_client.upload_image(
                    Config.S3_BUCKET_NAME, image_data, image_key
                )

            # when logoNameInput is empty, set logo_url to empty string
            if not logoNameInput:
                logo_url = ""
            settings_data = {
                "orgId": org_id,
                "logoUrl": logo_url,
                "color": data.get("color"),
                "logoName": logoNameInput,
                "notificationEnabled": notificationEnabled,
                "smsEnabled": smsEnabled,
                "emailEnabled": emailEnabled,
            }

            is_all_location_disabled = all(
                location.get("enabled", False) is False for location in locations
            )

            if is_all_location_disabled:
                settings_data["notificationEnabled"] = False
            current_app.logger.info(f"updating settings data: {settings_data}")
            dynamodb_client.put_setting(settings_data)
            dynamodb_client.update_location_settings(org_id, locations)

            return (
                jsonify({"message": "Settings saved successfully"}),
                200,
            )

        except Exception as e:
            current_app.logger.error(
                f"error in uploading image and saving settings for org_id {org_id} - error: {str(e)}"
            )
            current_app.logger.error(traceback.format_exc())
            return jsonify({"error": str(e)}), 500

    @app.route("/organization/<org_id>/setting", methods=["GET"])
    def get_settings(org_id):
        try:
            existing_setting = dynamodb_client.get_setting(org_id)
            if not existing_setting:
                return jsonify(None, 200)
            locations_setting = dynamodb_client.get_setting_location_associations(
                org_id
            )
            existing_setting["locations"] = locations_setting
            return (
                jsonify(existing_setting),
                200,
            )
        except Exception as e:
            current_app.logger.error(
                f"error in getting setting of {org_id} - error: {str(e)}"
            )
            return jsonify({"error": str(e)}), 500

    @app.route("/location/<location_id>/setting", methods=["GET"])
    def get_location_settings(location_id):
        try:
            current_app.logger.info(f"getting setting for location {location_id}")
            if not location_id:
                return jsonify({"error": "location_id is required"}), 400

            location_setting = dynamodb_client.get_setting_by_location(location_id)
            if not location_setting:
                return jsonify({"error": "location setting not found"}), 404
            org_id = location_setting.get("orgId")
            org_setting = dynamodb_client.get_setting(org_id)
            location_setting["logoUrl"] = org_setting.get("logoUrl")
            location_setting["themeColor"] = org_setting.get("color")
            return jsonify(location_setting), 200

        except Exception as e:
            current_app.logger.error(
                f"error in getting setting for location {location_id} - error: {str(e)}"
            )
            return jsonify({"error": str(e)}), 500

    @app.route("/location/<location_id>/enabled", methods=["GET"])
    def verify_store_enabled(location_id):
        try:
            location_setting = dynamodb_client.get_setting_by_location(location_id)
            is_enabled = location_setting and location_setting.get("enabled", False)
            return jsonify({"enabled": is_enabled}), 200
        except Exception as e:
            current_app.logger.error(
                f"error in verifying store enabled for location {location_id} - error: {str(e)}"
            )
            return jsonify({"error": str(e)}), 500

    @app.route("/webhooks/order/complete", methods=["POST"])
    def order_complete_notification():
        try:
            data = request.get_json()
            # Extract relevant data
            notification_type = data.get("type")
            if notification_type != "order.complete":
                current_app.logger.info(f"event type is not order.complete")
                return jsonify({"message": "order event is not complete"}), 200

            order_data = data.get("data", {})
            order_id = order_data.get("id")

            exist_tasks = dynamodb_client.get_order_tasks(order_id) or []

            for task in exist_tasks:
                if task.get("type") == "send_customer_feedback":
                    return (
                        jsonify({"message": "feedback notification already sent"}),
                        200,
                    )

            if not order_id:
                return jsonify({"error": "order_id is required"}), 400

            customer = order_data.get("consumer") or {}
            org = order_data.get("organization")
            org_setting = dynamodb_client.get_setting(org)

            notification_enabled = False
            if org_setting and isinstance(org_setting.get("notificationEnabled"), bool):
                notification_enabled = org_setting.get("notificationEnabled")

            if not notification_enabled:
                return jsonify({"message": "notification is disabled"}), 200

            location_setting = dynamodb_client.get_setting_by_location(
                order_data.get("location")
            )

            location_enabled = False
            if location_setting and isinstance(location_setting.get("enabled"), bool):
                location_enabled = location_setting.get("enabled")

            if not location_enabled:
                return jsonify({"message": "location notification is disabled"}), 200

            actions = []

            email_enabled = (
                org_setting.get("emailEnabled", False) if org_setting else False
            )

            sms_enabled = org_setting.get("smsEnabled", False) if org_setting else False
            customer_phone = customer.get("phone")
            customer_email = customer.get("email")

            if email_enabled and customer_email:
                actions.append(
                    {
                        "type": "send_feedback_email",
                        "data": {
                            "orderId": order_id,
                            "customerEmail": customer_email,
                            "location": order_data.get("location"),
                            "organization": order_data.get("organization"),
                            "logoUrl": org_setting.get("logoUrl"),
                            "color": org_setting.get("color"),
                            "locationName": location_setting.get("name"),
                            "customerName": customer.get("name"),
                        },
                    }
                )
            if sms_enabled and customer_phone:
                actions.append(
                    {
                        "type": "send_feedback_sms",
                        "data": {
                            "orderId": order_id,
                            "phone": customer.get("phone"),
                            "location": order_data.get("location"),
                            "organization": order_data.get("organization"),
                            "color": org_setting.get("color"),
                            "locationName": location_setting.get("name"),
                            "customerName": customer.get("name"),
                        },
                    }
                )

            if len(actions) == 0:
                return (
                    jsonify({"message": "notification is disabled for sms and email"}),
                    200,
                )

            task = {
                "orderId": order_id,
                "type": "send_customer_feedback",
                "actions": actions,
                "description": "Send feedback notification when order complete",
                "timestamp": datetime.now().isoformat(),
                "triggerAfterInMinutes": int(
                    os.getenv("FEEDBACK_NOTIFICATION_DELAY_IN_MINUTES", "15")
                ),
                "status": "pending",
                "location": order_data.get("location"),
            }

            updated_data = dynamodb_client.create_pending_task(task)
            return (
                jsonify(
                    {
                        "success": True,
                        "message": "received completed order",
                        "data": updated_data,
                    }
                ),
                200,
            )

        except Exception as e:
            current_app.logger.error(
                f"error in order complete notification - error: {str(e)}"
            )
            return jsonify({"error": str(e)}), 500

    return app


@click.group(invoke_without_command=True)
@click.pass_context
def cli(ctx):
    """Feedback Service CLI"""
    if ctx.invoked_subcommand is None:
        ctx.invoke(serve)


@cli.command()
@click.option("--host", default="0.0.0.0", help="Host to bind to")
@click.option("--port", default=5000, help="Port to bind to")
@click.option("--debug", is_flag=True, help="Enable debug mode")
def serve(host, port, debug):
    """Run the feedback service"""
    app = create_app()
    port = int(os.environ.get("PORT", port))
    # Enable hot reload in development
    if debug:
        app.debug = True
        app.config["TEMPLATES_AUTO_RELOAD"] = True
    app.run(host=host, port=port, debug=debug, use_reloader=True)


@cli.command(name="check-pending-tasks")
def check_pending_tasks():
    try:
        print("Starting pending feedback check job")
        handle_feedback_task()
        print("Completed pending feedback check job")
        sys.exit(0)
    except Exception as e:
        print(f"Error in pending feedback check job: {str(e)}")
        sys.exit(1)


if __name__ == "__main__":
    cli()
