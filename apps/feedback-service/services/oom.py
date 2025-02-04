import requests
from typing import Dict
import os


class OomClient:
    """Oolio Order Management API Client"""

    def __init__(self):
        base_url = os.getenv("OOM_SERVICE_HOST") + "/management"
        api_token = os.getenv("OOM_SERVICE_HOST_API_TOKEN")
        self.base_url = base_url
        self.headers = {"Authorization": f"Bearer {api_token}"}

    def get(self, endpoint: str) -> Dict:
        """Make GET request to OOM API"""
        try:
            response = requests.get(f"{self.base_url}/{endpoint}", headers=self.headers)
            response.raise_for_status()
            return response.json()
        except requests.exceptions.RequestException as e:
            raise Exception(f"OOM API request failed: {str(e)}")

    def get_order(self, order_id: str) -> Dict:
        return self.get(f"orders/{order_id}")

    def get_menu(self, location_id: str) -> Dict:
        return self.get(f"pos-location/{location_id}/menus")

    def get_location(self, location_id: str) -> Dict:
        return self.get(f"pos-location/{location_id}/location")

    def get_customer_orders(self, member_id: str) -> Dict:
        return self.get(f"orders/consumer/{member_id}")
