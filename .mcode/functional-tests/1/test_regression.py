import requests, pytest
BASE = "http://localhost:8080"

@pytest.fixture(autouse=True, scope="module")
def up():
    assert requests.get(BASE + "/", timeout=10).status_code == 200

def test_static_root_served():
    r = requests.get(BASE + "/", timeout=10)
    assert r.status_code == 200 and "sample.csv" in r.text

@pytest.mark.parametrize("p", ["/orgs", "/rounds", "/pairs", "/members"])
def test_existing_get_endpoints_still_respond(p):
    assert requests.get(BASE + p, timeout=10).status_code == 200

def test_unknown_path_404():
    assert requests.get(BASE + "/nonexistent", timeout=10).status_code == 404
