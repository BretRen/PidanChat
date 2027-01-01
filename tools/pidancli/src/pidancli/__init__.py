import json
import os
import sys
from typing import cast

import questionary
import typer
from platformdirs import user_config_path
from rich import print
from rich.console import Console

from pidancli.errors import catch_app_errors
from pidancli.pocketbase import login_pocketbase, refresh_auth
from pidancli.types import AuthRecord, ConfigError, JSONValue
from pidancli.utils import check_health, extract_base_url

app = typer.Typer(help="CLI tool for initializing and authenticating with PidanChat.")

console = Console()


config_dir = user_config_path(appname="pidanchat-cli", ensure_exists=True)
config_file = config_dir / "config.json"


class Config:
    @staticmethod
    def save(config: dict[str, object]):

        if sys.platform != "win32":
            config_dir.chmod(0o700)

        text = json.dumps(config, indent=2, ensure_ascii=False)

        if sys.platform == "win32":
            _ = config_file.write_text(text, encoding="utf-8")
        else:
            fd = os.open(
                config_file,
                flags=os.O_CREAT | os.O_WRONLY | os.O_TRUNC,  # Flags
                mode=0o600,
            )
            with os.fdopen(fd, "w", encoding="utf-8") as f:
                _ = f.write(text)

    @staticmethod
    def load() -> JSONValue:
        try:
            return cast(
                JSONValue,
                json.loads(config_file.read_text(encoding="utf-8")),
            )
        except FileNotFoundError:
            return None
        except (json.JSONDecodeError, UnicodeDecodeError, KeyError) as e:
            raise ConfigError("Invalid configuration file.") from e
        except PermissionError as e:
            raise ConfigError(
                "Failed to open configuration file: access is denied."
            ) from e
        except OSError as e:
            raise ConfigError("Failed to open configuration file") from e

    @staticmethod
    def get_value(data: JSONValue, key: str) -> JSONValue | None:
        if not isinstance(data, dict):
            return None
        return data.get(key)


@app.command(help="Log in with email and password and save the token.")
def login():
    base_url = Config.get_value(Config.load(), "base_url")
    if not isinstance(base_url, str) or not base_url:
        print("Please initialize using `init` first.")
        raise typer.Abort()

    print(
        "[red]Never share your account information with anyone! Please ensure that this CLI has not been tampered with by others.[/red]"
    )

    while True:
        email = cast(str | None, questionary.text("Email:").ask())

        if email is None:
            raise typer.Abort()

        password = cast(
            str | None,
            questionary.password("Password:").ask(),
        )

        if password is None:
            raise typer.Abort()

        if len(password) < 8:
            print("[yellow]The password must be at least 8 characters long.[/yellow]")
            continue

        with console.status("Please wait...", spinner="dots"):
            ok, payload = login_pocketbase(base_url, email, password)

        if not ok:
            console.print(f"[red]{payload}[/red]")
            continue

        result = cast(dict[str, object], payload)
        raw_record = result.get("record")
        # basedpyright’s type checking is really strict.
        record: dict[str, object] | None = (
            cast(dict[str, object], raw_record)
            if isinstance(raw_record, dict)
            else None
        )
        raw_name = record.get("name") if record is not None else None
        name = raw_name if isinstance(raw_name, str) else None

        loaded = Config.load()
        current: dict[str, JSONValue] = (  # euhhh hate type checking
            cast(dict[str, JSONValue], loaded) if isinstance(loaded, dict) else {}
        )
        Config.save({**current, "token": result["token"], "auth": result["record"]})

        print(f"[green]Logged in as {name}[/green]")
        return


@app.command(help="Initialize CLI")
def init():
    print("Go to any page on PidanChat, copy the URL above, and paste it here.")
    url = cast(str | None, questionary.text("Base url:").ask())
    if url is None:
        raise typer.Abort()

    base_url = extract_base_url(url)
    healthy = False
    error = ""
    with console.status("Please wait...", spinner="dots"):
        (healthy, error) = check_health(base_url)

    if not healthy:
        print(
            f"[red]Invalid base URL: health check failed ({base_url})\nError: {error}[/red]"
        )
        raise typer.Abort()

    _ = Config().save({"base_url": base_url})

    print("[green]Done![/green]")


@app.command(help="Get Version Number and About")
def version():
    print("PidanCLI v0.1.0\nDeveloped by Pidan")


@app.command()
def whoami():
    base_url = Config.get_value(Config.load(), "base_url")
    if not isinstance(base_url, str) or not base_url:
        print("Please initialize using `init` first.")
        raise typer.Abort()

    auth_record = Config.get_value(Config.load(), "auth")
    if not isinstance(auth_record, dict) or not auth_record:
        print("Please login first.")
        raise typer.Abort()

    auth_record = cast(AuthRecord, cast(object, auth_record))

    status = (
        "[green]Verified[/green]"
        if auth_record["verified"]
        else "[yellow]Unverified[/yellow]"
    )

    # The space is intentional, I think it looks quite good.
    print(
        f"""
        [dim]Id:[/dim]           [cyan]{auth_record["id"]}[/cyan]
        [dim]Name:[/dim]         [bold]{auth_record["name"]}[/bold]
        [dim]Email:[/dim]        [underline blue]{auth_record["email"]}[/underline blue]
        [dim]Email Status:[/dim] {status}
    """
    )


@app.command()
def logout():
    loaded = Config.load()
    current: dict[str, JSONValue] = (  # euhhh hate type checking
        cast(dict[str, JSONValue], loaded) if isinstance(loaded, dict) else {}
    )

    Config.save({**current, "auth": None, "token": None})
    print("[green]Done[/green]")


@app.command()
def refresh():
    base_url = Config.get_value(Config.load(), "base_url")
    if not isinstance(base_url, str) or not base_url:
        print("Please initialize using `init` first.")
        raise typer.Abort()

    token = Config.get_value(Config.load(), "token")
    if not isinstance(token, str) or not token:
        print("Please login first.")
        raise typer.Abort()

    with console.status("Please wait...", spinner="dots"):
        ok, payload = refresh_auth(base_url, token)

    if not ok:
        console.print(f"[red]{payload}[/red]")
        raise typer.Abort()

    result = cast(dict[str, object], payload)
    loaded = Config.load()
    current: dict[str, JSONValue] = (  # euhhh hate type checking
        cast(dict[str, JSONValue], loaded) if isinstance(loaded, dict) else {}
    )
    Config.save({**current, "token": result["token"], "auth": result["record"]})

    print("[green]Done[/green]")


config_app = typer.Typer(help="Operations related to configuration files")
app.add_typer(config_app, name="config")


@config_app.command()
def reset():
    confirm = cast(
        bool, questionary.confirm("Are you sure? This cannot be undo.", False).ask()
    )
    if not confirm:
        return

    Config.save({})
    print("[green]Done[/green]")


@app.command()
def status() -> None:
    cfg = Config.load()
    messages: list[str] = []

    raw_url = Config.get_value(cfg, "base_url")
    base_url = raw_url if isinstance(raw_url, str) and raw_url else None

    raw_token = Config.get_value(cfg, "token")
    token = raw_token if isinstance(raw_token, str) and raw_token else None

    # Server status
    online = False
    if base_url is not None:
        online, _ = check_health(base_url)
        if online:
            messages.append("[dim]Server Status:[/dim] [green]Online[/green]")
        else:
            messages.append("[dim]Server Status:[/dim] [red]Offline[/red]")
            messages.append(
                "[blue]Tip:[/blue] Check your connection or run [bold]init[/bold] to reset the base URL."
            )
    else:
        messages.append("[dim]Server Status:[/dim] [yellow]Unknown[/yellow]")
        messages.append(
            "[blue]Tip:[/blue] Run [bold]init[/bold] to configure the base URL."
        )

    # Credentials
    if token is not None:
        messages.append("[dim]Credentials:[/dim] [green]Saved[/green]")
    else:
        messages.append("[dim]Credentials:[/dim] [yellow]Not logged in[/yellow]")
        messages.append("[blue]Tip:[/blue] Run [bold]login[/bold] to sign in.")

    # Session status
    if online and token is not None and base_url is not None:
        valid, _ = refresh_auth(base_url, token)
        if valid:
            messages.append("[dim]Session Status:[/dim] [green]Valid[/green]")
        else:
            messages.append("[dim]Session Status:[/dim] [red]Error[/red]")
            messages.append(
                "[blue]Tip:[/blue] Unable to refresh your session. Try running [bold]login[/bold] again."
            )
    else:
        messages.append("[dim]Session Status:[/dim] [yellow]Unknown[/yellow]")

    print("\n".join(messages))


# So smart to use this thing
# Actually its my first time write decorator
@catch_app_errors
def main():
    app()
