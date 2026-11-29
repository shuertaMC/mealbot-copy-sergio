"""Functional tests for mealbot HTTP routes and the `pair` command.

Two instances are used:
  * REAL  (localhost:8080, lifecycle app, real JWT auth) - auth behaviour checks.
  * FAKE  (localhost:8081, copy of the repo built in /tmp/mbfake with
    GetFakeAuthHandler wired in and `pair` run in test mode so no Mailgun is
    needed) - business-logic checks. Same Postgres DB.
"""
import io
import os
import subprocess
import time
import uuid

import pytest
import requests

REAL = "http://localhost:8080"
FAKE = "http://localhost:8081"
FAKE_DIR = "/tmp/mbfake"
DB_URL = os.environ.get(
    "DATABASE_URL", "postgres://mealbot:mealbot@localhost:5432/mealbot?sslmode=disable"
)
RUN = uuid.uuid4().hex[:8]
ORG = f"ftrun_{RUN}"
ADMIN = f"admin_{RUN}@example.com"
CSV = (
    "Name,Email,College,Year\n"
    "Ann,ann@example.com,SM,2019\n"
    "Bob,bob@example.com,SM,2019\n"
    "Cat,cat@example.com,TD,2020\n"
    "Dan,dan@example.com,TD,2020\n"
)
T = 10


@pytest.fixture(scope="session", autouse=True)
def fake_server():
    env = dict(os.environ, PORT="8081", DATABASE_URL=DB_URL)
    p = subprocess.Popen([os.path.join(FAKE_DIR, "mealbot-fake")], cwd=FAKE_DIR, env=env,
                         stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    for _ in range(50):
        try:
            requests.get(FAKE + "/", timeout=1)
            break
        except requests.RequestException:
            time.sleep(0.2)
    else:
        p.kill()
        pytest.fail("fake-auth server did not start")
    yield
    p.terminate()
    p.wait(timeout=10)
    subprocess.run(
        ["psql", DB_URL, "-c",
         f"DELETE FROM pairs WHERE organization='{ORG}';"
         f"DELETE FROM rounds WHERE organization='{ORG}';"
         f"DELETE FROM members WHERE organization='{ORG}';"
         f"DELETE FROM organizations WHERE name='{ORG}';"],
        capture_output=True)


# ---- auth (real server) ----
class TestAuth:
    def test_real_server_static_root(self):
        assert requests.get(REAL + "/", timeout=T).status_code == 200

    def test_unauthenticated_request_is_blocked(self):
        r = requests.get(REAL + "/orgs", params={"admin": ADMIN}, timeout=T)
        assert "orgs" not in r.text

    def test_invalid_bearer_token_blocked(self):
        r = requests.get(REAL + "/orgs", params={"admin": ADMIN}, timeout=T,
                         headers={"Authorization": "Bearer not.a.jwt"})
        assert "orgs" not in r.text

    def test_options_preflight_cors(self):
        r = requests.options(REAL + "/orgs", timeout=T, headers={"Origin": "http://x.test"})
        assert r.headers.get("Access-Control-Allow-Origin") == "http://x.test"
        assert "POST" in r.headers.get("Access-Control-Allow-Methods", "")


# NOTE: LogAndWrite (log.go, unchanged from origin) never calls WriteHeader, so
# success responses are 200 even where handlers pass StatusCreated.
# ---- organizations ----
class TestOrg:
    def test_create_org(self):
        r = requests.post(FAKE + "/org", params={"admin": ADMIN}, json={"org": ORG}, timeout=T)
        assert r.status_code == 200, r.text
        assert "Successfully created" in r.text

    def test_create_org_duplicate_fails(self):
        r = requests.post(FAKE + "/org", params={"admin": ADMIN}, json={"org": ORG}, timeout=T)
        assert r.status_code == 500

    def test_create_org_empty_name(self):
        r = requests.post(FAKE + "/org", params={"admin": ADMIN}, json={"org": ""}, timeout=T)
        assert r.status_code == 500

    def test_create_org_bad_json(self):
        r = requests.post(FAKE + "/org", params={"admin": ADMIN}, data="{nope", timeout=T)
        assert r.status_code == 400

    def test_create_org_missing_admin(self):
        r = requests.post(FAKE + "/org", json={"org": ORG}, timeout=T)
        assert r.status_code == 400

    def test_create_org_wrong_method(self):
        assert requests.get(FAKE + "/org", timeout=T).status_code == 405

    def test_get_orgs(self):
        r = requests.get(FAKE + "/orgs", params={"admin": ADMIN}, timeout=T)
        assert r.status_code == 200
        assert r.json() == {"orgs": [ORG]}

    def test_get_orgs_unknown_admin_empty(self):
        r = requests.get(FAKE + "/orgs", params={"admin": "nobody_" + RUN}, timeout=T)
        assert r.status_code == 200 and r.json() == {"orgs": []}

    def test_get_orgs_missing_admin(self):
        assert requests.get(FAKE + "/orgs", timeout=T).status_code == 400

    def test_set_cross_match_trait(self):
        r = requests.post(FAKE + "/crossmatchtrait", params={"org": ORG}, json={"trait": "college"},
                          timeout=T)
        assert r.status_code == 200, r.text


# ---- members ----
class TestMembers:
    def test_upload_members_csv(self):
        files = {"members": (f"ft_{RUN}.csv", io.BytesIO(CSV.encode()), "text/csv")}
        r = requests.post(FAKE + "/members", params={"org": ORG}, files=files, timeout=T)
        assert r.status_code == 200, r.text
        body = r.json()
        assert {m["email"] for m in body["members"]} == {
            "ann@example.com", "bob@example.com", "cat@example.com", "dan@example.com"}
        assert sorted(body["traits"]) == ["college", "year"]

    def test_get_members(self):
        r = requests.get(FAKE + "/members", params={"org": ORG}, timeout=T)
        assert r.status_code == 200
        body = r.json()
        assert len(body["members"]) == 4
        assert body["crossMatchTrait"] == "college"
        assert sorted(body["traits"]) == ["college", "year"]

    def test_get_members_missing_org_param(self):
        assert requests.get(FAKE + "/members", timeout=T).status_code == 400

    def test_upload_csv_without_name_column(self):
        files = {"members": (f"ft_bad_{RUN}.csv", io.BytesIO(b"Email,X\na@b.c,1\n"), "text/csv")}
        r = requests.post(FAKE + "/members", params={"org": ORG}, files=files, timeout=T)
        assert r.status_code == 500

    def test_upload_without_file(self):
        r = requests.post(FAKE + "/members", params={"org": ORG},
                          files={"other": ("x.csv", io.BytesIO(b"x"))}, timeout=T)
        assert r.status_code == 400


# ---- rounds ----
class TestRounds:
    def test_add_round_past(self):
        r = requests.post(FAKE + "/round", params={"org": ORG, "round": "2019-01-02 10:55:00"},
                          timeout=T)
        assert r.status_code == 200, r.text

    def test_add_round_future(self):
        r = requests.post(FAKE + "/round", params={"org": ORG, "round": "2099-01-02 10:55:00"},
                          timeout=T)
        assert r.status_code == 200

    def test_get_rounds(self):
        r = requests.get(FAKE + "/rounds", params={"org": ORG}, timeout=T)
        assert r.status_code == 200
        assert r.json()["rounds"] == ["2019-01-02 10:55:00Z", "2099-01-02 10:55:00Z"]

    def test_reschedule_round(self):
        r = requests.post(FAKE + "/round",
                          params={"org": ORG, "round": "2099-06-06 06:06:00", "roundId": "1"},
                          timeout=T)
        assert r.status_code == 200, r.text
        rounds = requests.get(FAKE + "/rounds", params={"org": ORG}, timeout=T).json()["rounds"]
        assert rounds[1] == "2099-06-06 06:06:00Z"

    def test_add_round_invalid_date(self):
        r = requests.post(FAKE + "/round", params={"org": ORG, "round": "garbage"}, timeout=T)
        assert r.status_code == 400

    def test_add_round_missing_round_param(self):
        assert requests.post(FAKE + "/round", params={"org": ORG}, timeout=T).status_code == 400

    def test_get_rounds_missing_org(self):
        assert requests.get(FAKE + "/rounds", timeout=T).status_code == 400

    def test_remove_round(self):
        requests.post(FAKE + "/round", params={"org": ORG, "round": "2099-07-07 07:07:00"}, timeout=T)
        assert len(requests.get(FAKE + "/rounds", params={"org": ORG}, timeout=T).json()["rounds"]) == 3
        r = requests.delete(FAKE + "/round", params={"org": ORG, "roundId": "2"}, timeout=T)
        assert r.status_code == 200, r.text
        assert len(requests.get(FAKE + "/rounds", params={"org": ORG}, timeout=T).json()["rounds"]) == 2


# ---- pair command + pairs ----
class TestPair:
    def test_pairs_empty_before_pair_command(self):
        r = requests.get(FAKE + "/pairs", params={"org": ORG}, timeout=T)
        assert r.status_code == 200
        assert not (r.json().get("roundPairs") or [])

    def test_pair_command_runs_due_round(self):
        p = subprocess.run([os.path.join(FAKE_DIR, "mealbot-fake"), "pair"], cwd=FAKE_DIR,
                           env=dict(os.environ, DATABASE_URL=DB_URL), capture_output=True,
                           text=True, timeout=60)
        assert p.returncode == 0, p.stdout + p.stderr
        out = subprocess.run(
            ["psql", DB_URL, "-tAc",
             f"SELECT done FROM rounds WHERE organization='{ORG}' AND id=0"],
            capture_output=True, text=True).stdout.strip()
        assert out == "t"

    def test_get_pairs_after_pair_command(self):
        r = requests.get(FAKE + "/pairs", params={"org": ORG}, timeout=T)
        assert r.status_code == 200, r.text
        rp = r.json()["roundPairs"]
        assert len(rp) >= 1
        emails = set()
        for pr in rp[0]:
            emails.add(pr["member1"]["Email"]); emails.add(pr["member2"]["Email"])
        assert emails <= {"ann@example.com", "bob@example.com", "cat@example.com", "dan@example.com"}
        assert len(emails) == 4

    def test_get_pairs_missing_org(self):
        assert requests.get(FAKE + "/pairs", timeout=T).status_code == 400

    def test_pair_unrecognized_argument(self):
        p = subprocess.run([os.path.join(FAKE_DIR, "mealbot-fake"), "bogus"], cwd=FAKE_DIR,
                           capture_output=True, text=True, timeout=30)
        assert p.returncode == 0 and "not recognized" in p.stdout
