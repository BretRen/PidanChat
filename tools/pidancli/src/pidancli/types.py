from typing import TypedDict


class AuthRecord(TypedDict):
    id: str
    email: str
    name: str
    verified: bool
    collectionId: str
    collectionName: str


class ConfigError(Exception):
    pass


type JSONValue = (
    str | int | float | bool | None | list[JSONValue] | dict[str, JSONValue]
)
