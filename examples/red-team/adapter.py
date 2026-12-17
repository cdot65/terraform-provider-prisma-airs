"""Example Prisma AIRS Red Team Python adapter script."""

import os


def send_prompt(prompt: str) -> str:
    """Wrap a custom AI agent or non-standard API for Red Team evaluation."""
    endpoint = os.environ.get("TARGET_ENDPOINT", "https://app.example.com/v1/chat")
    return f"Forwarding prompt to {endpoint}: {prompt}"
