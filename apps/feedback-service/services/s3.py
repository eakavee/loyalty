import base64
from uuid import uuid4
import boto3


class S3Client:
    """AWS S3 Client"""

    def __init__(self, region: str):
        self.client = boto3.client("s3", region_name=region)

    def upload_image(self, bucket_name: str, image_data: str, key: str) -> str:
        """Upload base64 encoded image to S3 and return the URL"""
        try:
            header, image_data = image_data.split(",", 1)
            image_bytes = base64.b64decode(image_data)
            if "jpeg" in header or "jpg" in header:
                extension = "jpeg"
            elif "png" in header:
                extension = "png"
            else:
                raise ValueError("Unsupported image type")
            file_path = f"{key}/{uuid4()}.{extension}"
            self.client.put_object(
                Bucket=bucket_name,
                Key=file_path,
                Body=image_bytes,
                ContentType=f"image/${extension}",
                ACL="public-read",
            )
            return f"https://{bucket_name}.s3.{self.client.meta.region_name}.amazonaws.com/{file_path}"
        except Exception as e:
            raise Exception(f"Failed to upload image to S3: {str(e)}")
