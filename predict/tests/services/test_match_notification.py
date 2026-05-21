from datetime import UTC, datetime

import msgspec
from predict.api.lifespan import format_match_notification
from predict.schema import OutgoingMessage, UpcomingMatch


def test_outgoing_message_serializes_camel_case() -> None:
    msg = OutgoingMessage(
        text="hello",
        created_at=1716000000000,
        number="441234567890",
    )
    data = msgspec.json.decode(msgspec.json.encode(msg))
    assert data == {
        "text": "hello",
        "createdAt": 1716000000000,
        "number": "441234567890",
        "chat": None,
    }


def test_outgoing_message_omits_none_fields_correctly() -> None:
    msg = OutgoingMessage(text="hi", created_at=0)
    data = msgspec.json.decode(msgspec.json.encode(msg))
    assert data["number"] is None
    assert data["chat"] is None


def test_format_match_notification_single_match() -> None:
    matches = [
        UpcomingMatch(
            match_id="1",
            match_datetime_utc=datetime(2026, 5, 20, 14, 0, tzinfo=UTC),
            home="Arsenal",
            away="Chelsea",
        ),
    ]
    result = format_match_notification(matches)
    assert "Arsenal vs Chelsea" in result
    assert "15:00" in result
    assert "20 May" in result


def test_format_match_notification_multiple_matches() -> None:
    matches = [
        UpcomingMatch(
            match_id="1",
            match_datetime_utc=datetime(2026, 5, 20, 14, 0, tzinfo=UTC),
            home="Arsenal",
            away="Chelsea",
        ),
        UpcomingMatch(
            match_id="2",
            match_datetime_utc=datetime(2026, 5, 20, 18, 30, tzinfo=UTC),
            home="Liverpool",
            away="Man City",
        ),
    ]
    result = format_match_notification(matches)
    lines = result.strip().split("\n")
    assert lines[0] == "Upcoming matches in the next 24 hours:"
    assert "Arsenal vs Chelsea — 20 May, 15:00" in result
    assert "Liverpool vs Man City — 20 May, 19:30" in result


def test_format_match_notification_no_timezone_label() -> None:
    matches = [
        UpcomingMatch(
            match_id="1",
            match_datetime_utc=datetime(2026, 5, 20, 14, 0, tzinfo=UTC),
            home="Team A",
            away="Team B",
        ),
    ]
    result = format_match_notification(matches)
    assert "UTC" not in result
    assert "BST" not in result
    assert "GMT" not in result
