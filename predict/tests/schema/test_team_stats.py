from predict.schema.team_stats import TeamStats


def test_name_casefolded() -> None:
    team = TeamStats(name="Arsenal", attack=1.0, defense=1.0)
    assert team.name == "arsenal"


def test_negative_attack_clamped_to_zero() -> None:
    team = TeamStats(name="team", attack=-1.0, defense=1.0)
    assert team.attack == 0.0


def test_negative_defense_clamped_to_zero() -> None:
    team = TeamStats(name="team", attack=1.0, defense=-2.5)
    assert team.defense == 0.0


def test_valid_values_unchanged() -> None:
    team = TeamStats(name="team", attack=1.5, defense=0.8)
    assert team.attack == 1.5
    assert team.defense == 0.8
