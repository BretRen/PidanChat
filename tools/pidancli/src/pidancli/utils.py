from urllib.parse import urlparse

import httpx


def extract_base_url(raw_url: str) -> str:
    raw_url = raw_url.strip()
    if not raw_url.startswith(("http://", "https://")):
        raw_url = f"http://{raw_url}"

    parsed = urlparse(raw_url)
    return f"{parsed.scheme}://{parsed.netloc}"


def check_health(base_url: str, timeout: float = 5.0) -> tuple[bool, str]:
    api = base_url + "/api/health"
    try:
        res = httpx.get(api, timeout=timeout)
    except httpx.TimeoutException:
        return False, "connection timed out"
    except httpx.HTTPError as exc:
        return False, exc.__class__.__name__

    if not res.is_success:
        return False, f"HTTP {res.status_code}"
    return True, "ok"
