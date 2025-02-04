from sendgrid import SendGridAPIClient
from sendgrid.helpers.mail import Mail
import os
from typing import Dict, Any


class SendGridClient:
    def __init__(self):
        self.api_key = os.getenv("SENDGRID_API_KEY")
        if not self.api_key:
            raise Exception("SENDGRID_API_KEY is missing")
        self.client = SendGridAPIClient(self.api_key)

    def send_feedback_email(
        self, to_email: str, template_id: str, dynamic_template_data: Dict[str, Any]
    ) -> bool:
        try:
            message = Mail(
                from_email=os.getenv("SENDGRID_FROM_EMAIL"), to_emails=to_email
            )
            message.template_id = template_id
            message.dynamic_template_data = dynamic_template_data
            response = self.client.send(message)
            return response.status_code in [200, 201, 202]
        except Exception as e:
            print(f"Error sending email via SendGrid: {str(e)}")
            return False
