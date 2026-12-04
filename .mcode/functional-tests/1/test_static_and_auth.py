import os
import pytest
import requests

BASE = "http://localhost:%s" % os.environ.get("PORT", "8080")
T = 10


@pytest.fixture(autouse=True, scope="module")
def _up():
    requests.get(BASE + "/privacy.html", timeout=T).raise_for_status()


def test_privacy_html_served():
    r = requests.get(BASE + "/privacy.html", timeout=T)
    assert r.status_code == 200
    assert "<html" in r.text.lower()


def test_sample_csv_served():
    r = requests.get(BASE + "/sample.csv", timeout=T)
    assert r.status_code == 200
    assert r.text.startswith("Name,Email,College,Year")


def test_unknown_static_404():
    r = requests.get(BASE + "/nonexistent", timeout=T)
    assert r.status_code == 404


@pytest.mark.parametrize("path", ["/members", "/orgs", "/org", "/rounds", "/round", "/pairs", "/crossmatchtrait"])
def test_api_without_auth_returns_empty_200(path):
    # Characterization: auth middleware logs the error and returns without
    # writing a response, so Go's default 200 with empty body is sent.
    r = requests.get(BASE + path, timeout=T)
    assert r.status_code == 200
    assert r.text == ""


def test_api_malformed_bearer_header_empty_body():
    r = requests.get(BASE + "/members", headers={"Authorization": "Basic abc"}, timeout=T)
    assert r.status_code == 200 and r.text == ""


def test_options_preflight_cors_echoes_origin():
    r = requests.options(BASE + "/members", headers={"Origin": "http://x.test"}, timeout=T)
    assert r.status_code == 200
    assert r.headers["Access-Control-Allow-Origin"] == "http://x.test"
    assert "Authorization" in r.headers["Access-Control-Allow-Headers"]
    assert r.headers["Access-Control-Allow-Methods"] == "GET, POST, DELETE"
