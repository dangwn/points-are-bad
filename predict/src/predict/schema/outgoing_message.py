import msgspec


class OutgoingMessage(msgspec.Struct, rename="camel"):
    text: str
    created_at: int
    number: str | None = None
    chat: str | None = None
