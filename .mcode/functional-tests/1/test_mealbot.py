import os, subprocess, requests, pytest

BASE = "http://localhost:" + os.environ.get("PORT", "8080")
REPO = os.path.abspath(os.path.join(os.path.dirname(__file__), "..", "..", ".."))
BIN = os.path.join(REPO, "mealbot")


def run_bin(args, env_extra=None, timeout=15):
    env = dict(os.environ)
    env.update(env_extra or {})
    return subprocess.run([BIN] + args, cwd=REPO, env=env, capture_output=True, text=True, timeout=timeout)


def test_healthz_ok():
    r = requests.get(BASE + "/healthz", timeout=5)
    assert r.status_code == 200
    assert r.json() == {"status": "ok"}


def test_healthz_no_auth_needed():
    r = requests.get(BASE + "/healthz", headers={"Authorization": "Bearer junk"}, timeout=5)
    assert r.status_code == 200


def test_static_served():
    r = requests.get(BASE + "/privacy.html", timeout=5)
    assert r.status_code == 200
    assert "html" in r.text.lower()


def test_static_missing_404():
    assert requests.get(BASE + "/nope-does-not-exist.html", timeout=5).status_code == 404


@pytest.mark.parametrize("path", ["/members", "/orgs", "/org", "/crossmatchtrait", "/rounds", "/round", "/pairs"])
def test_protected_rejects_unauthenticated(path):
    # Middleware blocks the handler silently (pre-existing behaviour: empty body, default 200)
    r = requests.get(BASE + path, timeout=5)
    assert r.text == ""


def test_protected_rejects_bad_token():
    r = requests.get(BASE + "/orgs", headers={"Authorization": "Bearer bad.token.value"}, timeout=5)
    assert r.text == ""


def test_invalid_port_startup_fails():
    p = run_bin([], {"PORT": "notaport"})
    assert p.returncode != 0
    assert "invalid PORT" in (p.stdout + p.stderr)


def test_out_of_range_port_startup_fails():
    p = run_bin([], {"PORT": "70000"})
    assert p.returncode != 0


def test_cli_unknown_arg():
    p = run_bin(["bogus"])
    assert p.returncode == 0
    assert "argument 'bogus' not recognized" in p.stdout
