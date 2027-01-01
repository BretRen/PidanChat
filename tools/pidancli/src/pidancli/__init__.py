import json
import os
import pathlib
import sys
from typing import TypedDict, cast

import questionary
import typer
from platformdirs import user_config_path
from rich import print
from rich.console import Console

from pidancli.pocketbase import login_pocketbase, refresh_auth
from pidancli.utils import check_health, extract_base_url

app = typer.Typer(help="CLI tool for initializing and authenticating with PidanChat.")

console = Console()

type JSONValue = (
    str | int | float | bool | None | list[JSONValue] | dict[str, JSONValue]
)

config_dir = user_config_path(appname="pidanchat-cli", ensure_exists=True)
config_file = config_dir / "config.json"


class AuthRecord(TypedDict):
    id: str
    email: str
    name: str
    verified: bool
    collectionId: str
    collectionName: str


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
        if not pathlib.Path.is_file(config_file):
            return None
        return cast(
            JSONValue,
            json.loads(config_file.read_text(encoding="utf-8")),
        )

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

    try:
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
    except KeyError as e:
        print(
            f"[bold red]Error:[/bold red] Your configuration file is likely corrupted because the key {e} does not exist."
        )
        raise typer.Abort()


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
def status():
    try:
        cfg = Config.load()
        message: str = ""
        raw_url = Config.get_value(cfg, "base_url")
        base_url: str | None = raw_url if isinstance(raw_url, str) and raw_url else None

        raw_token = Config.get_value(cfg, "token")
        token: str | None = (
            raw_token if isinstance(raw_token, str) and raw_token else None
        )

        if base_url is not None:
            ok, _ = check_health(base_url)
            if not ok:
                message += "[dim]Server Status:[/dim] [red]Unhealthy[/red]\n[blue]Tip:[/blue] It means your base URL isn't working, use init command to init to reset it.\n"
            else:
                message += "[dim]Server Status:[/dim] [green]Health[/green]\n"
        else:
            message += "[dim]Base URL:[/dim] [yellow]Not init yet[/yellow]\n[blue]Tip:[/blue] It means you aren't init yet, use the init command to init to init.\n"

        if token is not None:
            message += "[dim]Login Status:[/dim] [green]Logged in[/green]\n"
        else:
            message += "[dim]Login Status:[/dim] [yellow]Not logged in[/yellow]\n[blue]Tip:[/blue] It means you aren't login yet, use the login command to login\n"

        if token is not None and base_url is not None:
            ok, _ = refresh_auth(base_url, token)
            if not ok:
                message += "[dim]Session Status:[/dim] [red]Error[/red]\n[blue]Tip:[/blue] It means your session no longer working, use the login command to re-login\n"
            else:
                message += "[dim]Session Status:[/dim] [green]Good[/green]\n"

        print(message)
    except json.JSONDecodeError:
        print(
            "[red]Error:[/red] Your configuration file is corrupted, reset it using the `config reset` command."
        )


def main():
    app()
