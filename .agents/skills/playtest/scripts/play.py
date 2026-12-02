#!/usr/bin/env python3
"""Play C'est la vie through its ConnectRPC JSON API (the same calls the web client makes).

Run with:  python -X utf8 play.py <session> <command> [args]
A session is a name; its guest token and Life id live in <state dir>/<session>.json, so many sessions can run side by
side (one per path you are testing). Every `new` makes a fresh guest account (an account holds at most 8 Souls).

Environment:
  CLV_API        API base, default http://localhost:8080 (the Go server; the Vite dev server proxies the same paths)
  CLV_PLAY_DIR   state dir, default <system temp>/clv-playtest

Commands:
  new [country|territory|-] [year|-] [--gentle]
                                        new guest + new Soul (country: vietnam, china, korea…; a Territory id such as
                                        vietnam_south or korea_north picks that Territory)
  status                                the Life or Soul now: stats, money, work, Office, facts, Pursuits, Figures
  adv [n]                               Advance up to n times; prints each year; stops at a decision or a stage change.
                                        One Advance plays every year up to the next card (as the web clock does): to
                                        act in a quiet year, use `spend` right after, it lists that year's rows
  choose <choice_id>                    answer the pending decision (a card, Judgment, the Gate, the potion, the End)
  pursuit <main> [secondary]            change Pursuit (in the Afterlife: a Realm Pursuit, e.g. the way to the Gate)
  work <action> [target]                focus|search|accept|apply|retire|study_credential|night_school|buy|forge
  spend                                 list Spend & invest rows (choice ids), the Lối sống settings and the pending
                                        financing card
  run [--until-age N] [--until-stage S] [--prefer word1,word2] [--max N] [--through-scenes]
                                        advance and answer cards by a simple policy (first choice whose id or label
                                        holds a preferred word, else the first choice); for fast-forwarding only.
                                        It stops at a stage change and before a stage scene (Judgment, an Offer,
                                        the Gate, the potion, the Kalpa), unless --through-scenes
                                        One Advance runs to the next card, so --until-age stops at the first card
                                        at or past that age, not on the birthday itself
  token                                 print the guest token (to open this Soul in the browser, see SKILL.md)
  raw <Method> ['<json>'] [--path a.b.c]
                                        any RPC, printed in full (lifeId is filled in); --path picks one field,
                                        e.g. `raw GetLife --path life.investments.businesses`
"""
import json
import os
import sys
import tempfile
import urllib.error
import urllib.request

API = os.environ.get("CLV_API", "http://localhost:8080").rstrip("/") + "/cestlavie.v1.LifeService/"
STATE_DIR = os.environ.get("CLV_PLAY_DIR", os.path.join(tempfile.gettempdir(), "clv-playtest"))


def call(method, body, token=None):
    req = urllib.request.Request(API + method, data=json.dumps(body).encode(), method="POST")
    req.add_header("Content-Type", "application/json")
    if token:
        req.add_header("Authorization", "Bearer " + token)
    try:
        with urllib.request.urlopen(req, timeout=180) as r:
            return json.loads(r.read().decode("utf-8"))
    except urllib.error.HTTPError as e:
        sys.exit(f"RPC {method} failed: HTTP {e.code} {e.read().decode('utf-8', 'replace')}")
    except urllib.error.URLError as e:
        sys.exit(f"cannot reach {API}: {e.reason} (is the server running? set CLV_API)")


def state_path(session):
    return os.path.join(STATE_DIR, f"{session}.json")


def load(session):
    p = state_path(session)
    if not os.path.exists(p):
        return {}
    with open(p, encoding="utf-8") as f:
        return json.load(f)


def save(session, st):
    os.makedirs(STATE_DIR, exist_ok=True)
    with open(state_path(session), "w", encoding="utf-8") as f:
        json.dump({k: v for k, v in st.items() if not k.startswith("_")}, f, ensure_ascii=False)


def remember_shown(st, years):
    """Keep the Spend & invest options of the last year on screen: one Advance plays every year up to the next card,
    and GetLife reads the Life at its last logged action, so its options carry an older year (2026-11-30 playtest).
    `spend` lists these, the way the web client uses the options of the year it shows."""
    for y in reversed(years or []):
        if y.get("investments"):
            st["shownYear"], st["shownInvest"] = y.get("year"), y["investments"]
            save(st["_session"], st)
            return


def decision_no(life):
    return life.get("decisionNo", 0)  # proto3 JSON drops a zero


# ---------- printing ----------

def effects_line(effects):
    return ", ".join(f"{e.get('stat')}{e.get('delta', 0):+d}" for e in effects or [])


def print_decision(d, header=">>> DECISION"):
    print(f"  {header} [{d.get('eventId', '')}] {d.get('title', '')}")
    if d.get("text"):
        print("      " + d["text"].replace("\n", " "))
    for f in d.get("figures") or []:
        print("      figure:", json.dumps(f, ensure_ascii=False))
    for c in d.get("choices") or []:
        extra = []
        for k in ("risk", "detail", "lockedReason"):
            if c.get(k):
                extra.append(f"{k}={c[k]}")
        if c.get("effects"):
            extra.append("hints=" + ",".join(f"{e.get('key')}{e.get('direction', 0):+d}" for e in c["effects"]))
        if c.get("offer"):
            o = c["offer"]
            pay = o.get("pay")
            pay = pay.get("nominal", 0) if isinstance(pay, dict) else (pay or 0)
            extra.append(f"offer={o.get('rankName')} pay={pay:.0f} change={o.get('payChange', 0)}%")
        print(f"      - {c.get('id')}: {c.get('label')}  {' '.join(extra)}")


def print_year(y):
    stats = y.get("stats") or y.get("realmStats") or {}
    # the hell depth is 0 outside the Hell and the web hides it then (bars.tsx): so does the CLI
    s = " ".join(f"{k[:5]}={v}" for k, v in stats.items() if not (k == "depth" and not v))
    extra = ""
    if y.get("realmId"):
        extra += f" realm={y['realmId']}"
    if y.get("afterlifeMoney"):
        extra += f" soulmoney={y['afterlifeMoney']}"
    m = y.get("money")
    if m:
        nw = (m.get("netWorth") or {}).get("real", 0)
        inc = (m.get("yearlyIncome") or {}).get("real", 0)
        extra += f" networth$={nw:.0f} income$={inc:.0f}"
    w = y.get("work") or {}
    if w.get("occupationName"):
        extra += f" job={w.get('occupationName')}/{w.get('rankName')}"
    if (w.get("office") or {}).get("title"):
        extra += f" office={w['office']['title']}"
    died = f" DIED ({y.get('deathCause', '')})" if y.get("died") else ""
    print(f"== {y.get('year')} age {y.get('age', 0)} | {s}{extra}{died}")
    for e in y.get("entries") or []:
        why = f" ({e['explanation']})" if e.get("explanation") else ""
        money = f" [money {e['moneyChange']:+.0f} real]" if e.get("moneyChange") else ""
        print(f"   - [{e.get('kind', '')}/{e.get('eventId', '')}] {e.get('title', '')}: "
              f"{(e.get('text') or '').replace(chr(10), ' ')}{why}{money} {effects_line(e.get('effects'))}")
    if y.get("facts"):
        print("   facts:", ", ".join(f"{f.get('id')}={f.get('value', '')}" for f in y["facts"]))
    if y.get("decision"):
        print_decision(y["decision"])


def pending_of(life, years):
    """The decision the clock stopped on: a card in the last year, or a stage scene on the Life view."""
    for y in reversed(years or []):
        if y.get("decision"):
            return y["decision"]
    return life.get("pending")


# ---------- commands ----------

def cmd_new(session, args):
    gentle = "--gentle" in args
    args = [a for a in args if a != "--gentle"]
    g = call("CreateGuestSoul", {})
    body = {"gentle": gentle}
    if len(args) > 0 and args[0] != "-":
        # A Territory id (vietnam_south, korea_north) picks that Territory; a country id draws among its Territories.
        body["territory" if "_" in args[0] else "country"] = args[0]
    if len(args) > 1 and args[1] != "-":
        body["birthYear"] = int(args[1])
    life = call("StartLife", body, g["token"])["life"]
    save(session, {"token": g["token"], "lifeId": life["lifeId"]})
    keys = ("lifeId", "contentVersion", "birthYear", "territoryName", "polityName", "standing", "faith", "incomeFifth",
            "identity", "stats", "skills", "birthLifeExpectancy", "figures")
    print(json.dumps({k: life.get(k) for k in keys}, ensure_ascii=False, indent=1))
    print("(a second `new` with the same session name rolls a fresh Soul; the old one is left as it is)")


def cmd_status(st):
    life = call("GetLife", {"lifeId": st["lifeId"]}, st["token"])["life"]
    keys = ("stage", "status", "year", "territoryName", "standing", "faith", "stats", "skills", "pursuitMain",
            "pursuitSecondary", "facts", "residence", "kalpa", "livesLived", "realm", "role", "judgment", "gate",
            "imprints", "starving", "heirs", "afterlifeMoney")
    out = {k: life.get(k) for k in keys if life.get(k) not in (None, [], {})}
    if isinstance(out.get("stats"), dict) and not out["stats"].get("depth"):
        out["stats"] = {k: v for k, v in out["stats"].items() if k != "depth"}  # hidden at 0, as in the web
    m = life.get("money") or {}
    out["money"] = {k: m.get(k) for k in ("currencyUnit", "netWorth", "savings", "yearlyIncome", "debt", "incomeRank") if m.get(k)}
    w = dict(life.get("work") or {})
    w.pop("focusOptions", None)
    if life.get("stage") != "afterlife":  # the work view of the Life just ended means nothing in the Afterlife
        out["work"] = w
    print(json.dumps(out, ensure_ascii=False, indent=1))
    print("pursuits open:", [p["id"] for p in life.get("pursuits", []) if p.get("available")])
    locked = [f"{p['id']} ({p.get('lockedReason', '')})" for p in life.get("pursuits", []) if not p.get("available")]
    if locked:
        print("pursuits locked:", ", ".join(locked))
    focus = (life.get("work") or {}).get("focusOptions") or []
    if focus and life.get("stage") != "afterlife":  # the focus of the Life just ended, as with the work view
        print("focus options:", ", ".join(f"{f.get('id')} ({f.get('name')})" for f in focus))
    print("figures:", [(f.get("name"), f.get("role"), f.get("age"), "alive" if f.get("alive") else "dead")
                       for f in life.get("figures", [])])
    if life.get("pending"):
        print_decision(life["pending"], ">>> PENDING")
    inv_pending = (life.get("investments") or {}).get("pending")
    if inv_pending:  # a business offer or a financing card waits in Spend & invest, not on the year
        print_decision(inv_pending, ">>> FINANCING (answer it with `choose`)")


def cmd_adv(st, n):
    for _ in range(n):
        r = call("Advance", {"lifeId": st["lifeId"]}, st["token"])
        life, years = r["life"], r.get("years") or []
        for y in years:
            print_year(y)
        remember_shown(st, years)
        p = pending_of(life, years)
        if p and not any(y.get("decision") for y in years):
            print_decision(p, ">>> PENDING")
        if p and p.get("eventId") == "gate":  # the cost and the place of each rebirth, as the web shows under it
            for o in (life.get("gate") or {}).get("options") or []:
                print(f"      gate {o.get('id')}: {o.get('costText', '')}")
        if p or not years or life.get("stage") not in ("life", "afterlife"):
            print("stage:", life.get("stage"), "| status:", life.get("status"))
            return life, p
    return life, None


def cmd_choose(st, choice):
    life = call("GetLife", {"lifeId": st["lifeId"]}, st["token"])["life"]
    r = call("Choose", {"lifeId": st["lifeId"], "decisionNo": decision_no(life), "choiceId": choice}, st["token"])
    for e in r.get("outcome") or []:
        why = f" ({e['explanation']})" if e.get("explanation") else ""
        money = f" money{e['moneyChange']:+.1f} (real)" if e.get("moneyChange") else ""
        print(f" -> [{e.get('kind', '')}] {e.get('title', '')}: {e.get('text', '')}{why}{money} {effects_line(e.get('effects'))}")
    print("stage:", r["life"].get("stage"))


def cmd_pursuit(st, args):
    life = call("GetLife", {"lifeId": st["lifeId"]}, st["token"])["life"]
    r = call("SetPursuit", {"lifeId": st["lifeId"], "decisionNo": decision_no(life), "atYear": life.get("year"),
                            "main": args[0], "secondary": args[1] if len(args) > 1 else ""}, st["token"])
    for y in r.get("years") or []:
        print_year(y)
    now = call("GetLife", {"lifeId": st["lifeId"]}, st["token"])["life"]  # the reply's view may predate the change
    print("pursuit now:", now.get("pursuitMain"), now.get("pursuitSecondary", ""))


def cmd_work(st, args):
    life = call("GetLife", {"lifeId": st["lifeId"]}, st["token"])["life"]
    if not args or args[0] == "focus" and len(args) < 2:
        focus = (life.get("work") or {}).get("focusOptions") or []
        print("usage: work <action> [target]; focus options now:",
              ", ".join(f"{f.get('id')} ({f.get('name')})" for f in focus) or "none at this age")
        return
    r = call("ActOnWork", {"lifeId": st["lifeId"], "decisionNo": decision_no(life), "atYear": life.get("year"),
                           "action": args[0], "target": args[1] if len(args) > 1 else ""}, st["token"])
    for e in r.get("outcome") or []:
        print(f" -> {e.get('title', '')}: {e.get('text', '')} {effects_line(e.get('effects'))}")
    for y in r.get("years") or []:
        print_year(y)
    w = dict(r["life"].get("work") or {})
    focus = w.pop("focusOptions", None)
    print("work:", json.dumps(w, ensure_ascii=False))
    if focus:
        print("focus options:", [(f.get("id"), f.get("name")) for f in focus])


def cmd_spend(st):
    life = call("GetLife", {"lifeId": st["lifeId"]}, st["token"])["life"]
    if life.get("stage") not in ("life", "afterlife"):
        # Judgment, the Gate, the potion: no Spend & invest (2026-12-01: the Gate showed the last Life's rows).
        print(f"no Spend & invest at stage {life.get('stage')}; answer the pending scene first")
        return
    if life.get("stage") == "afterlife":
        r = call("Advance", {"lifeId": st["lifeId"], "decisionNo": decision_no(life)}, st["token"])
        opts = ((r.get("years") or [{}])[-1].get("afterlifeSpending")) or life.get("afterlifeSpending") or []
        for o in opts:
            print(f"- {o.get('choiceId')} | {o.get('title')} afford={o.get('affordable', False)} price={o.get('price')}")
        return
    inv = life.get("investments") or {}
    if st.get("shownInvest") and (st.get("shownYear") or 0) >= (life.get("year") or 0):
        inv = st["shownInvest"]
        print(f"(Spend & invest of {st.get('shownYear')}, the last year shown)")
    for o in inv.get("options") or []:
        # The ledger's money+/- is in real units; print both so a row's price can be checked against what it took
        # (2026-12-02: four agents reported "price 0.5, charged 8.3", the nominal price beside the real change).
        price = (o.get("price") or {}).get("nominal", 0)
        real = (o.get("price") or {}).get("real", 0)
        group = f"{o.get('groupTitle')} / " if o.get("groupTitle") else ""
        variant = o.get("variant") or ""
        if variant and variant.lower() in (o.get("title") or "").lower():
            variant = ""  # the title already names it ("lớp buổi tối lớp buổi tối")
        print(f"- {o.get('choiceId')} | {group}{o.get('title')} {variant} kind={o.get('kind')} "
              f"afford={o.get('affordable', False)} price={price:.1f} (real {real:.1f}) dark={o.get('dark', False)} {o.get('hint') or ''}")
    for g in inv.get("lifestyle") or []:  # "Lối sống": one setting per group, chosen like a spend row
        print(f"Lối sống / {g.get('title')}:")
        for o in g.get("options") or []:
            mark = "*" if o.get("selected") else " "
            print(f"  {mark} {o.get('choiceId')} | {o.get('title')}")
    if inv.get("pending"):
        print_decision(inv["pending"], ">>> FINANCING")
    holdings = {k: inv.get(k) for k in ("assets", "businesses", "hobbies", "habits") if inv.get(k)}
    if holdings:
        print("holdings:", json.dumps(holdings, ensure_ascii=False)[:2000])


def pick(decision, prefer):
    choices = decision.get("choices") or []
    for word in prefer:
        for c in choices:
            if word in c.get("id", "") or word.lower() in c.get("label", "").lower():
                return c["id"]
    return choices[0]["id"] if choices else None


def cmd_run(st, args):
    opts = {"--until-age": None, "--until-stage": None, "--prefer": "", "--max": "300"}
    # A stage scene (Judgment, a rebirth Offer, the Gate, the potion, the End) stops the run unless --through-scenes:
    # those are the scenes a playtest is there to read (2026-11-30: four agents let `run` answer their Judgment).
    through = "--through-scenes" in args
    args = [a for a in args if a != "--through-scenes"]
    start_stage = None
    i = 0
    while i < len(args):
        if args[i] in opts and i + 1 < len(args):
            opts[args[i]] = args[i + 1]
            i += 2
        else:
            sys.exit(f"unknown run option {args[i]}")
    prefer = [w for w in opts["--prefer"].split(",") if w]
    for _ in range(int(opts["--max"])):
        r = call("Advance", {"lifeId": st["lifeId"]}, st["token"])
        life, years = r["life"], r.get("years") or []
        for y in years:
            print_year(y)
        remember_shown(st, years)
        age = (years[-1].get("age", 0) if years else 0)
        start_stage = start_stage or life.get("stage")
        if not through and not opts["--until-stage"] and life.get("stage") != start_stage:
            print("stage changed to", life.get("stage"), "- stopping (add --through-scenes to go on)")
            return
        if opts["--until-stage"] and life.get("stage") == opts["--until-stage"]:
            print("reached stage", life.get("stage"))
            return
        if opts["--until-age"] and life.get("stage") == "life" and age >= int(opts["--until-age"]):
            print("reached age", age)
            return
        p = pending_of(life, years)
        if not p:
            if not years:
                print("nothing more to play; stage:", life.get("stage"))
                return
            continue
        event = p.get("eventId", "")
        if not through and (event in ("judgment", "gate", "potion", "kalpa") or event.startswith("offer:")):
            print_decision(p, ">>> STAGE SCENE (answer it with `choose`)")
            return
        choice = pick(p, prefer)
        if choice is None:
            print("a decision without choices; stopping")
            return
        print(f"   ** auto-choose {choice} on [{p.get('eventId', '')}] {p.get('title', '')}")
        call("Choose", {"lifeId": st["lifeId"], "decisionNo": decision_no(life), "choiceId": choice}, st["token"])
    print("stopped after --max steps")


def main():
    if len(sys.argv) < 3:
        print(__doc__)
        return
    session, cmd, args = sys.argv[1], sys.argv[2], sys.argv[3:]
    if cmd == "new":
        cmd_new(session, args)
        return
    st = load(session)
    if not st:
        sys.exit(f"no session {session!r}: start one with `new`")
    st["_session"] = session
    if cmd == "status":
        cmd_status(st)
    elif cmd == "adv":
        cmd_adv(st, int(args[0]) if args else 1)
    elif cmd == "choose":
        cmd_choose(st, args[0])
    elif cmd == "pursuit":
        cmd_pursuit(st, args)
    elif cmd == "work":
        cmd_work(st, args)
    elif cmd == "spend":
        cmd_spend(st)
    elif cmd == "run":
        cmd_run(st, args)
    elif cmd == "token":
        print(st["token"])
    elif cmd == "raw":
        path = None
        if "--path" in args:
            i = args.index("--path")
            path, args = args[i + 1], args[:i] + args[i + 2:]
        body = json.loads(args[1]) if len(args) > 1 else {}
        body.setdefault("lifeId", st["lifeId"])
        out = call(args[0], body, st["token"])
        for key in (path.split(".") if path else []):
            out = out[int(key)] if isinstance(out, list) else (out or {}).get(key)
        print(json.dumps(out, ensure_ascii=False, indent=1))
    else:
        print(__doc__)


if __name__ == "__main__":
    main()
