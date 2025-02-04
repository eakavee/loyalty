from typing import Dict, Any
import os
from services.sendgrid import SendGridClient


def prepare_email_data(actionData: Dict[str, Any]) -> Dict[str, Any]:
    review_app_url = os.getenv(
        "FEEDBACK_REVIEW_APP_URL", "https://feedback.oolio.dev/order"
    )
    order_id = actionData.get("orderId")
    feedback_url = f"{review_app_url}/{order_id}"
    logo_url = actionData.get("logoUrl")
    store_name = actionData.get("locationName")
    color = actionData.get("color")

    return {
        "store": {"name": store_name, "color": color, "logo": logo_url},
        "url": feedback_url,
    }


def send_feedback_email(data: Dict) -> bool:

    # Prepare feedback URL

    # Prepare email data
    template_data = prepare_email_data(data)
    # Send email
    template_id = os.getenv(
        "SENDGRID_FEEDBACK_TEMPLATE_ID",
        "d-71ee4f0753bf4330afd743b2b8c4ca12",
    )
    customer_email = data.get("customerEmail")
    sendgrid_client = SendGridClient()

    success = sendgrid_client.send_feedback_email(
        to_email=customer_email,
        template_id=template_id,
        dynamic_template_data=template_data,
    )
    return success
