#!/usr/bin/env python3
"""
Example validation server for zrok
Run: python3 example-validation-server.py
"""

from flask import Flask, request, jsonify
import json
import logging
from datetime import datetime

app = Flask(__name__)
logging.basicConfig(level=logging.INFO)
logger = logging.getLogger(__name__)

# Validation rules example
VALIDATION_RULES = {
    # Allow only specific users
    "allowed_users": [
        "user1@example.com",
        "user2@example.com",
        "vova.grebenshchikov@softwareone.com",
    ],
    # Forbid specific backend modes
    "forbidden_backend_modes": ["vpn", "socks"],
    # Forbid specific target URLs
    "forbidden_targets": ["localhost:22", "localhost:3306"],
    # Allow only specific share modes
    "allowed_share_modes": ["private", "public"],
    # Maximum shares per user
    "max_shares_per_user": 1,
}


@app.route("/validate-share", methods=["POST"])
def validate_share():
    """Validate share request from zrok controller"""

    try:
        # Get request data
        data = request.get_json()
        logger.info(f"Received validation request: {json.dumps(data, indent=2)}")

        # Extract data
        account_id = data.get("account_id")
        email = data.get("email")
        share_mode = data.get("share_mode")
        backend_mode = data.get("backend_mode")
        reserved = data.get("reserved")
        unique_name = data.get("unique_name", "")
        target = data.get("target", "")
        share_token = data.get("share_token", "")
        timestamp = data.get("timestamp")

        # Check required fields
        if not all([account_id, email, share_mode, backend_mode]):
            return jsonify({"allowed": False, "reason": "Missing required fields"}), 400

        # Apply validation rules

        # 1. Check allowed users
        if email not in VALIDATION_RULES["allowed_users"]:
            return jsonify(
                {
                    "allowed": False,
                    "reason": f"User {email} is not in allowed users list",
                }
            ), 200

        # 2. Check forbidden backend modes
        if backend_mode in VALIDATION_RULES["forbidden_backend_modes"]:
            return jsonify(
                {
                    "allowed": False,
                    "reason": f"Backend mode {backend_mode} is forbidden",
                }
            )

        # 3. Check forbidden target URLs
        for forbidden_target in VALIDATION_RULES["forbidden_targets"]:
            if forbidden_target in target:
                return jsonify(
                    {
                        "allowed": False,
                        "reason": f"Target {target} contains forbidden pattern {forbidden_target}",
                    }
                )

        # 4. Check allowed share modes
        if share_mode not in VALIDATION_RULES["allowed_share_modes"]:
            return jsonify(
                {"allowed": False, "reason": f"Share mode {share_mode} is not allowed"}
            )

        # 5. Additional logic for reserved shares (disabled for testing)
        # if reserved:
        #     if not unique_name:
        #         return jsonify({
        #             'allowed': False,
        #             'reason': 'Reserved shares must have unique names'
        #         })

        # 6. Security check for target URL (disabled for testing)
        # if target:
        #     if target.startswith('http://') and 'localhost' in target:
        #         return jsonify({
        #             'allowed': False,
        #             'reason': 'HTTP localhost targets are not allowed for security reasons'
        #         })

        # All checks passed
        logger.info(
            f"Validation approved for user {email}, share_mode={share_mode}, backend_mode={backend_mode}, share_token={share_token}"
        )

        return jsonify({"allowed": True, "reason": "All validation checks passed"})

    except Exception as e:
        logger.error(f"Error during validation: {str(e)}")
        return jsonify(
            {"allowed": False, "reason": f"Internal validation error: {str(e)}"}
        ), 500


@app.route("/health", methods=["GET"])
def health_check():
    """Health check endpoint"""
    return jsonify(
        {
            "status": "healthy",
            "timestamp": datetime.utcnow().isoformat(),
            "service": "zrok-validation-server",
        }
    )


if __name__ == "__main__":
    logger.info("Starting zrok validation server on port 8080")
    app.run(host="0.0.0.0", port=8080, debug=True)
