import msgspec
import pytest
from predict.schema.request import PredictRequest


@pytest.fixture
def decoder() -> msgspec.json.Decoder[PredictRequest]:
    return msgspec.json.Decoder(PredictRequest)


def test_strips_team_names() -> None:
    req = PredictRequest(home_team="  Arsenal ", away_team=" Chelsea  ")
    assert req.home_team == "Arsenal"
    assert req.away_team == "Chelsea"


def test_defaults() -> None:
    req = PredictRequest(home_team="a", away_team="b")
    assert req.n_sims == 100
    assert req.use_best_ev is False


def test_n_sims_must_be_positive(
    decoder: msgspec.json.Decoder[PredictRequest],
) -> None:
    payload = b'{"home_team": "a", "away_team": "b", "n_sims": 0}'
    with pytest.raises(msgspec.ValidationError):
        decoder.decode(payload)


def test_empty_team_name_rejected(
    decoder: msgspec.json.Decoder[PredictRequest],
) -> None:
    payload = b'{"home_team": "", "away_team": "b"}'
    with pytest.raises(msgspec.ValidationError):
        decoder.decode(payload)
