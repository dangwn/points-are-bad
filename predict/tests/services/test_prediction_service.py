import pytest
from predict.schema.team_stats import TeamStats
from predict.services.prediction import PredictionService


@pytest.fixture
def service() -> PredictionService:
    return PredictionService()


@pytest.fixture
async def loaded_service(
    service: PredictionService, teams: list[TeamStats]
) -> PredictionService:
    await service.update(teams, "test load")
    return service


class TestReadiness:
    def test_not_ready_when_empty(self, service: PredictionService) -> None:
        assert service.ready is False

    async def test_ready_after_update(self, loaded_service: PredictionService) -> None:
        assert loaded_service.ready is True

    def test_status_reflects_not_ready(self, service: PredictionService) -> None:
        status = service.status
        assert status.ready is False
        assert status.team_count == 0
        assert status.last_refreshed_at is None


class TestUpdate:
    async def test_update_sets_reason(self, loaded_service: PredictionService) -> None:
        assert loaded_service.status.last_refresh_reason == "test load"

    async def test_update_sets_refreshed_at(
        self, loaded_service: PredictionService
    ) -> None:
        assert loaded_service.status.last_refreshed_at is not None

    async def test_update_clears_error(
        self, service: PredictionService, teams: list[TeamStats]
    ) -> None:
        service.record_error("some error")
        await service.update(teams, "fix")
        assert service.status.last_error is None

    async def test_update_registers_teams(
        self, loaded_service: PredictionService, teams: list[TeamStats]
    ) -> None:
        assert loaded_service.status.team_count == len(teams)
        assert loaded_service.status.team_names == frozenset(t.name for t in teams)


class TestPredict:
    async def test_predict_returns_scores(
        self, loaded_service: PredictionService
    ) -> None:
        home, away = await loaded_service.predict("team a", "team b", 100, False)
        assert isinstance(home, int)
        assert isinstance(away, int)

    async def test_predict_best_ev(self, loaded_service: PredictionService) -> None:
        home, away = await loaded_service.predict("team a", "team b", 100, True)
        assert isinstance(home, int)
        assert isinstance(away, int)

    async def test_predict_unknown_team_raises(
        self, loaded_service: PredictionService
    ) -> None:
        with pytest.raises(KeyError):
            await loaded_service.predict("team a", "nonexistent", 100, False)


class TestRecordMethods:
    def test_record_check_sets_timestamp(self, service: PredictionService) -> None:
        service.record_check()
        assert service.status.last_checked_at is not None

    def test_record_error_sets_error(self, service: PredictionService) -> None:
        service.record_error("connection failed")
        assert service.status.last_error == "connection failed"
