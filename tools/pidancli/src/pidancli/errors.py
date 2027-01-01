import sys
from typing import cast

import httpx

from pidancli.types import ConfigError

JSONValue = str | int | float | bool | None | list["JSONValue"] | dict[str, "JSONValue"]


def _message_of(value: JSONValue) -> str:
    if not isinstance(value, dict):
        return ""
    msg = value.get("message")
    return msg.strip() if isinstance(msg, str) else ""


def response_error_message(body: JSONValue) -> str:
    if isinstance(body, dict):
        data = body.get("data")
        if isinstance(data, dict):
            errors: list[str] = []
            for key, value in data.items():
                message = _message_of(value)
                if not message:
                    continue
                if (
                    key == "email"
                    and isinstance(value, dict)
                    and value.get("code") == "validation_not_unique"
                ):
                    errors.append("The email already registered, please login")
                else:
                    label = key[:1].upper() + key[1:]
                    errors.append(f"{label}: {message}")

            if errors:
                return "\n".join(errors)

    return _message_of(body)


def api_error_message(response: httpx.Response) -> str:
    try:
        body = cast(JSONValue, response.json())
    except ValueError:
        body = None

    return (
        response_error_message(body) or f"Request failed (HTTP {response.status_code})."
    )


from collections.abc import Callable
from functools import wraps


def catch_app_errors[**P, R](func: Callable[P, R]) -> Callable[P, R | None]:
    @wraps(func)
    def wrapper(*args: P.args, **kwargs: P.kwargs) -> R | None:
        try:
            return func(*args, **kwargs)
        except ConfigError as e:
            print(f"An error occurred while reading the configuration file: {e}")
            sys.exit(1)

    return wrapper
