from typing import cast

import httpx

from pidancli.errors import JSONValue, api_error_message


def login_pocketbase(
    base_url: str, identity: str, password: str, timeout: float = 5.0
) -> tuple[bool, dict[str, object] | str]:
    root = base_url.removesuffix("/").removesuffix("/api/v1").removesuffix("/api")
    url = f"{root}/api/collections/users/auth-with-password"

    try:
        res = httpx.post(
            url,
            json={"identity": identity, "password": password},
            timeout=timeout,
        )
    except httpx.TimeoutException:
        return False, "Connection timed out."
    except httpx.HTTPError as exc:
        return False, f"Network error ({exc.__class__.__name__})."

    if not res.is_success:
        return False, api_error_message(res)

    try:
        body = cast(JSONValue, res.json())
    except ValueError:
        return False, "Invalid JSON response from server."

    if not isinstance(body, dict):
        return False, "Unexpected response format from server."

    return True, cast(dict[str, object], body)


def refresh_auth(base_url: str, token: str) -> tuple[bool, dict[str, object] | str]:
    root = base_url.removesuffix("/").removesuffix("/api/v1").removesuffix("/api")
    url = f"{root}/api/collections/users/auth-refresh"

    try:
        res = httpx.post(url, headers={"Authorization": f"Bearer {token}"})
    except httpx.TimeoutException:
        return False, "Connection timed out."
    except httpx.HTTPError as exc:
        return False, f"Network error ({exc.__class__.__name__})."

    if not res.is_success:
        return False, api_error_message(res)

    try:
        body = cast(JSONValue, res.json())
    except ValueError:
        return False, "Invalid JSON response from server."

    if not isinstance(body, dict):
        return False, "Unexpected response format from server."

    return True, cast(dict[str, object], body)
