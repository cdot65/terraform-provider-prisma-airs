"""Minimal Prisma AIRS Red Team Python adapter script."""

import os


def send_prompt(prompt: str) -> str:
    """Forward a Red Team prompt to a custom application wrapper."""
    endpoint = os.environ.get("TARGET_ENDPOINT", "https://app.example.com/v1/chat")
    return f"Adapter placeholder targeting {endpoint}: {prompt}"
