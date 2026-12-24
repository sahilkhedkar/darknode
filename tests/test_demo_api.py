from demo_api.main import clock, get_user, health, list_users


def test_health_is_available() -> None:
    assert health() == {"status": "ok"}


def test_user_response_is_stable_in_baseline_mode() -> None:
    response = get_user(1)
    assert response["active"] is True


def test_user_list_has_expected_shape() -> None:
    response = list_users(limit=2)
    assert response["count"] == 2
    assert len(response["items"]) == 2


def test_clock_is_a_noise_fixture() -> None:
    first = clock()["now"]
    second = clock()["now"]
    assert first != second
