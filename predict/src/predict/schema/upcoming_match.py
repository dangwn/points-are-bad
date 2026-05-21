from datetime import datetime

import msgspec


class UpcomingMatch(msgspec.Struct):
    match_id: str
    match_datetime_utc: datetime
    home: str
    away: str
