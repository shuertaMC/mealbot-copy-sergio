import datetime, json, os, threading, time, uuid
from http.server import BaseHTTPRequestHandler, HTTPServer

import jwt
import pytest
import requests
from cryptography import x509
from cryptography.hazmat.primitives import hashes, serialization
from cryptography.hazmat.primitives.asymmetric import rsa
from cryptography.x509.oid import NameOID

BASE = "http://localhost:%s" % os.environ.get("PORT", "8080")
ISS = os.environ.get("AUTH0_ISSUER", "http://127.0.0.1:9099/")
AUD = os.environ.get("AUTH0_AUDIENCE", "mealbot-ft")
JWKS_PORT = int(os.environ.get("AUTH0_JWKS_URL", "http://127.0.0.1:9099/jwks.json").split(":")[2].split("/")[0])
KID = "ft-key"
RUN = "ftrun_" + uuid.uuid4().hex[:8]
OBSERVED = os.path.join(os.path.dirname(__file__), "observed.jsonl")


def _mk_key():
    key = rsa.generate_private_key(public_exponent=65537, key_size=2048)
    name = x509.Name([x509.NameAttribute(NameOID.COMMON_NAME, "ft")])
    now = datetime.datetime.utcnow()
    cert = (x509.CertificateBuilder().subject_name(name).issuer_name(name).public_key(key.public_key())
            .serial_number(x509.random_serial_number()).not_valid_before(now - datetime.timedelta(days=1))
            .not_valid_after(now + datetime.timedelta(days=1)).sign(key, hashes.SHA256()))
    import base64
    x5c = base64.b64encode(cert.public_bytes(serialization.Encoding.DER)).decode()
    pem = key.private_bytes(serialization.Encoding.PEM, serialization.PrivateFormat.PKCS8, serialization.NoEncryption())
    return pem, x5c


PEM, X5C = _mk_key()


@pytest.fixture(scope="session", autouse=True)
def jwks_server():
    body = json.dumps({"keys": [{"kty": "RSA", "kid": KID, "use": "sig", "x5c": [X5C]}]}).encode()

    class H(BaseHTTPRequestHandler):
        def do_GET(self):
            self.send_response(200); self.send_header("Content-Type", "application/json"); self.end_headers()
            self.wfile.write(body)
        def log_message(self, *a): pass

    srv = HTTPServer(("127.0.0.1", JWKS_PORT), H)
    threading.Thread(target=srv.serve_forever, daemon=True).start()
    if os.path.exists(OBSERVED):
        os.remove(OBSERVED)
    yield
    srv.shutdown()


@pytest.fixture(scope="session", autouse=True)
def app_up(jwks_server):
    r = requests.get(BASE + "/health", timeout=10)
    assert r.status_code == 200


def token(iss=ISS, aud=AUD, exp=3600, alg="RS256", key=None, kid=KID):
    claims = {"iss": iss, "aud": aud, "sub": "ft", "exp": int(time.time()) + exp}
    if alg == "HS256":
        return jwt.encode(claims, "secret" * 8, algorithm="HS256", headers={"kid": kid})
    return jwt.encode(claims, key or PEM, algorithm="RS256", headers={"kid": kid})


def auth(**kw):
    return {"Authorization": "Bearer " + token(**kw)}


def rec(name, method, path, resp, body=None):
    with open(OBSERVED, "a") as f:
        f.write(json.dumps({"name": name, "method": method, "endpoint": path, "status": resp.status_code,
                            "output": resp.text, "request": body}) + "\n")


def call(name, method, path, **kw):
    r = requests.request(method, BASE + path, timeout=15, **kw)
    rec(name, method, path, r, kw.get("json") or kw.get("data"))
    return r


ORG = RUN + "_org"
ADMIN = RUN + "_admin"
CSV = "Name,Email,College\nAlice %s,alice@%s.test,SM\nBob %s,bob@%s.test,SM\n" % (RUN, RUN, RUN, RUN)


def test_health_ok():
    r = call("test_health_ok", "GET", "/health")
    assert r.status_code == 200 and r.json() == {"status": "ok"}


def test_health_post_405():
    r = call("test_health_post_405", "POST", "/health")
    assert r.status_code == 405


def test_cors_preflight():
    r = call("test_cors_preflight", "OPTIONS", "/orgs", headers={"Origin": "http://example.test",
             "Access-Control-Request-Method": "GET"})
    assert r.status_code == 200
    assert r.headers.get("Access-Control-Allow-Origin") == "http://example.test"
    assert "Authorization" in r.headers.get("Access-Control-Allow-Headers", "")
    assert "POST" in r.headers.get("Access-Control-Allow-Methods", "")


def _rejected(name, headers):
    r = call(name, "GET", "/orgs?admin=" + ADMIN, headers=headers)
    # Existing behavior: middleware writes nothing -> empty 200; handler must NOT have run
    assert r.status_code == 200
    assert r.text == "" and "orgs" not in r.text


def test_missing_token_rejected():
    _rejected("test_missing_token_rejected", {})


def test_garbage_token_rejected():
    _rejected("test_garbage_token_rejected", {"Authorization": "Bearer not.a.jwt"})


def test_wrong_audience_rejected():
    _rejected("test_wrong_audience_rejected", auth(aud="other"))


def test_wrong_issuer_rejected():
    _rejected("test_wrong_issuer_rejected", auth(iss="http://evil/"))


def test_expired_token_rejected():
    _rejected("test_expired_token_rejected", auth(exp=-3600))


def test_hs256_token_rejected():
    _rejected("test_hs256_token_rejected", auth(alg="HS256"))


def test_foreign_key_signature_rejected():
    other, _ = _mk_key()
    _rejected("test_foreign_key_signature_rejected", auth(key=other))


def test_bad_scheme_rejected():
    _rejected("test_bad_scheme_rejected", {"Authorization": "Basic " + token()})


def test_valid_token_empty_orgs():
    r = call("test_valid_token_empty_orgs", "GET", "/orgs?admin=" + ADMIN, headers=auth())
    assert r.status_code == 200 and r.json() == {"orgs": []}


def test_orgs_missing_admin_400():
    r = call("test_orgs_missing_admin_400", "GET", "/orgs", headers=auth())
    assert r.status_code == 400


def test_create_org_and_list():
    r = call("test_create_org", "POST", "/org?admin=" + ADMIN, headers=auth(), json={"org": ORG})
    assert r.status_code == 200
    r = call("test_list_orgs_after_create", "GET", "/orgs?admin=" + ADMIN, headers=auth())
    assert r.status_code == 200 and r.json()["orgs"] == [ORG]


def test_create_org_duplicate_fails():
    r = call("test_create_org_duplicate_fails", "POST", "/org?admin=" + ADMIN, headers=auth(), json={"org": ORG})
    assert r.status_code == 500


def test_create_org_empty_name():
    r = call("test_create_org_empty_name", "POST", "/org?admin=" + ADMIN, headers=auth(), json={"org": ""})
    assert r.status_code >= 400


def test_org_wrong_method_405():
    r = call("test_org_wrong_method_405", "GET", "/org?admin=" + ADMIN, headers=auth())
    assert r.status_code == 405


def test_members_upload_and_get():
    r = call("test_members_upload", "POST", "/members?org=" + ORG, headers=auth(),
             files={"members": (RUN + ".csv", CSV)})
    assert r.status_code == 200, r.text
    body = r.json()
    assert len(body["members"]) == 2 and body["traits"] == ["college"]
    r = call("test_members_get", "GET", "/members?org=" + ORG, headers=auth())
    assert r.status_code == 200
    emails = sorted(m["email"] for m in r.json()["members"])
    assert emails == ["alice@%s.test" % RUN, "bob@%s.test" % RUN]


def test_crossmatchtrait_set():
    r = call("test_crossmatchtrait_set", "POST", "/crossmatchtrait?org=" + ORG, headers=auth(), json={"trait": "college"})
    assert r.status_code == 200
    r = call("test_members_get_crossmatch", "GET", "/members?org=" + ORG, headers=auth())
    assert r.json().get("crossMatchTrait") == "college"


def test_members_missing_org_400():
    r = call("test_members_missing_org_400", "GET", "/members", headers=auth())
    assert r.status_code == 400


def test_rounds_lifecycle():
    date = "2030-01-15T12:00:00Z"
    r = call("test_round_create", "POST", "/round?org=%s&round=%s" % (ORG, date), headers=auth())
    assert r.status_code == 200, r.text
    r = call("test_rounds_list", "GET", "/rounds?org=" + ORG, headers=auth())
    assert r.status_code == 200 and r.json()["rounds"] == [date.replace("T", " ")]
    new = "2030-02-20T08:30:00Z"
    r = call("test_round_reschedule", "POST", "/round?org=%s&round=%s&roundId=0" % (ORG, new), headers=auth())
    assert r.status_code == 200, r.text
    r = call("test_rounds_list_after_reschedule", "GET", "/rounds?org=" + ORG, headers=auth())
    assert r.json()["rounds"] == [new.replace("T", " ")]


def test_pairs_get():
    r = call("test_pairs_get", "GET", "/pairs?org=" + ORG, headers=auth())
    assert r.status_code == 200 and r.json() == {"roundPairs": []}


def test_pairs_with_seeded_pair():
    import subprocess
    psql = os.environ.get("PG_BIN", "/usr/lib/postgresql/14/bin") + "/psql"
    a, b = "alice@%s.test" % RUN, "bob@%s.test" % RUN
    sql = "INSERT INTO pairs (organization,id1,id2,extraId,round) VALUES ('%s','%s','%s','',0)" % (ORG, a, b)
    subprocess.run([psql, os.environ["DATABASE_URL"], "-v", "ON_ERROR_STOP=1", "-c", sql], check=True)
    r = call("test_pairs_get_with_pair", "GET", "/pairs?org=" + ORG, headers=auth())
    assert r.status_code == 200
    rp = r.json()["roundPairs"]
    assert len(rp) == 1 and {rp[0][0]["member1"]["email"], rp[0][0]["member2"]["email"]} == {a, b}
    subprocess.run([psql, os.environ["DATABASE_URL"], "-c", "DELETE FROM pairs WHERE organization='%s'" % ORG], check=True)


def test_pairs_missing_org_400():
    r = call("test_pairs_missing_org_400", "GET", "/pairs", headers=auth())
    assert r.status_code == 400


def test_round_delete():
    r = call("test_round_delete", "DELETE", "/round?org=%s&roundId=0" % ORG, headers=auth())
    assert r.status_code == 200, r.text
    r = call("test_rounds_list_after_delete", "GET", "/rounds?org=" + ORG, headers=auth())
    assert r.json()["rounds"] == []


def test_zz_cleanup():
    import subprocess
    psql = os.environ.get("PG_BIN", "/usr/lib/postgresql/14/bin") + "/psql"
    sql = ("DELETE FROM pairs WHERE organization='{o}'; DELETE FROM rounds WHERE organization='{o}'; "
           "DELETE FROM members WHERE organization='{o}'; DELETE FROM organizations WHERE name='{o}'").format(o=ORG)
    subprocess.run([psql, os.environ["DATABASE_URL"], "-c", sql], check=True)
    f = os.path.join(os.path.dirname(__file__), "..", "..", "..", "csv", RUN + ".csv")
    if os.path.exists(f):
        os.remove(f)
