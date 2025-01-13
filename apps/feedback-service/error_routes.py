import traceback
from flask import Flask, jsonify, request


def error_handlers(app: Flask):
    @app.errorhandler(Exception)
    def handle_exception(e):
        # Log the error
        app.logger.error(f"An error occurred: {str(e)}\n{traceback.format_exc()}")
        # Return a JSON response with error details
        response = jsonify({"error": "Internal Server Error", "message": str(e)})
        response.status_code = 500
        return response

    @app.errorhandler(404)
    def not_found(e):
        app.logger.info(
            "%s %s",
            request.method,
            request.full_path,
        )
        response = jsonify({"error": "not found"})
        response.status_code = 404
        return response

    @app.errorhandler(405)
    def method_not_allowed(e):
        return jsonify({"error": "Method Not Allowed"}), 405
