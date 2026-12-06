"""Unit tests for the status model. Run: python3 -m unittest discover -s scripts/status/tests -v"""
import datetime as dt
import pathlib
import sys
import tomllib
import unittest
from html.parser import HTMLParser

HERE = pathlib.Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parent))

import fmt  # noqa: E402
import model  # noqa: E402
import render_issue  # noqa: E402
import render_site  # noqa: E402

ROOT = HERE.parents[2]
# The real config, only for the tests that check the real file. Every other test uses CFG below, so moving a stage
# date in config.toml (a change request) never breaks a test of how the code works.
PROD = tomllib.loads((HERE.parent / "config.toml").read_text(encoding="utf-8"))
REVIEWS = tomllib.loads((ROOT / "docs" / "status" / "reviews.toml").read_text(encoding="utf-8"))


def stage(n, start, due):
    return {"n": n, "fa": f"مرحله {n}", "en": f"Stage {n}", "start": start, "due": due, "goal_fa": f"هدف {n}", "goal_en": f"Goal {n}"}


CFG = {
    "repo": "x/y", "mentor": "sobhanaz", "students": ["Moh4mmadNSZ", "sahandmusanezhad", "elshan85-mhz"],
    "pages_url": "https://x.github.io/y/", "timezone": "Asia/Tehran", "working_days": 5, "stale_after_hours": 3,
    "size_limit_lines": 400, "recent_merged": 8, "review_log_size": 30,
    "roles": {"web": {"fa": "فرانت", "en": "Front-end"}, "menu": {"fa": "منو", "en": "Menu"}, "orders": {"fa": "سفارش", "en": "Orders"}},
    "baseline": {"version": 2, "mvp_ready": "2026-12-14", "commitment": "2027-01-11"},
    "stages": [
        stage(0, "2026-11-14", "2026-11-20"),  # Saturday to Friday: 5 working days
        stage(1, "2026-11-21", "2026-12-09"),  # three full weeks: 15 working days
        stage(2, "2026-12-10", "2026-12-12"),  # starts on a Thursday, which is weekend; only Saturday is a working day
        stage(3, "2026-12-13", "2026-12-14"),  # Sunday and Monday
    ],
}
UTC = dt.timezone.utc
NOW = dt.datetime(2026, 11, 22, 12, 0, tzinfo=UTC)  # Sunday = working day 2 of stage 1


def issue(number, title, state="OPEN", reason=None, milestone="Week 1: x", labels=(), owners=()):
    return {"number": number, "title": title, "state": state, "stateReason": reason, "url": f"https://x/issues/{number}",
            "labels": [{"name": l} for l in labels],
            "milestone": {"title": milestone} if milestone else None,
            "assignees": [{"login": o} for o in owners]}


def pr(number, author="student", state="OPEN", draft=False, commits=(), reviews=(), requested=(), branch="order/W1-ORD-1-x",
       title="feat: x", additions=10, deletions=0, body=""):
    return {"number": number, "title": title, "body": body, "url": f"https://x/pull/{number}", "state": state,
            "isDraft": draft, "author": {"login": author}, "createdAt": "2026-11-22T10:00:00Z", "updatedAt": "2026-11-22T10:00:00Z",
            "headRefName": branch, "additions": additions, "deletions": deletions, "changedFiles": 1,
            "commits": [{"committedDate": c} for c in commits],
            "reviews": [{"author": {"login": a}, "state": s, "submittedAt": t} for a, s, t in reviews],
            "reviewRequests": [{"login": r} for r in requested], "labels": []}


class VisibleText(HTMLParser):
    """The text of the page that one language shows: everything except what is inside an element of the other language."""
    VOID = {"meta", "link", "br", "img", "input", "hr"}

    def __init__(self, hide):
        super().__init__()
        self.hide, self.stack, self.out = hide, [], []

    def handle_starttag(self, tag, attrs):
        if tag not in self.VOID:
            hidden = self.hide in (dict(attrs).get("class") or "").split() or tag in ("style", "script")
            self.stack.append(hidden or bool(self.stack and self.stack[-1]))

    def handle_endtag(self, tag):
        if tag not in self.VOID and self.stack:
            self.stack.pop()

    def handle_data(self, data):
        if not (self.stack and self.stack[-1]):
            self.out.append(data)


def visible(html, lang):
    parser = VisibleText("en" if lang == "fa" else "fa")
    parser.feed(html)
    return " ".join("".join(parser.out).split())


class FormatTests(unittest.TestCase):
    def test_jalali_known_dates(self):
        self.assertEqual(fmt.to_jalali(dt.date(2026, 11, 22)), (1405, 9, 1))   # 1 Azar 1405
        self.assertEqual(fmt.to_jalali(dt.date(2026, 11, 14)), (1405, 8, 23))  # 23 Aban 1405 (decision 0007)
        self.assertEqual(fmt.date_fa(dt.date(2026, 11, 22)), "۱ آذر")
        self.assertEqual(fmt.date_en(dt.date(2026, 11, 22)), "22 Nov")

    def test_persian_digits_and_bar(self):
        self.assertEqual(fmt.fa_digits(1405), "۱۴۰۵")
        self.assertEqual(fmt.bar(0, 69), "▱" * 10)
        self.assertEqual(fmt.bar(69, 69), "▰" * 10)
        self.assertEqual(fmt.bar(0, 0), "▱" * 10)


class LevelTests(unittest.TestCase):
    def level(self, y, m, d):
        lv = model.level_now(CFG, dt.date(y, m, d))
        return lv["stage"], lv["day"], lv["days"], lv["weekend"], lv["phase"]

    def test_level_follows_the_stage_dates_in_the_config(self):
        self.assertEqual(self.level(2026, 11, 13), (0, 0, 5, False, "before"))
        self.assertEqual(self.level(2026, 11, 14), (0, 1, 5, False, "running"))
        self.assertEqual(self.level(2026, 11, 21), (1, 1, 15, False, "running"))   # the day after stage 0 ends
        self.assertEqual(self.level(2026, 11, 22), (1, 2, 15, False, "running"))
        self.assertEqual(self.level(2026, 12, 9), (1, 15, 15, False, "running"))   # the last day of stage 1
        self.assertEqual(self.level(2026, 12, 13), (3, 1, 2, False, "running"))
        self.assertEqual(self.level(2026, 12, 14), (3, 2, 2, False, "running"))

    def test_weekend_keeps_the_last_working_day(self):
        self.assertEqual(self.level(2026, 11, 25), (1, 5, 15, False, "running"))  # Wednesday
        self.assertEqual(self.level(2026, 11, 26), (1, 5, 15, True, "running"))   # Thursday
        self.assertEqual(self.level(2026, 11, 27), (1, 5, 15, True, "running"))   # Friday
        self.assertEqual(self.level(2026, 11, 28), (1, 6, 15, False, "running"))  # Saturday

    def test_a_stage_that_starts_on_the_weekend(self):
        self.assertEqual(self.level(2026, 12, 10), (2, 0, 1, True, "running"))    # Thursday: nothing worked yet
        self.assertEqual(self.level(2026, 12, 12), (2, 1, 1, False, "running"))   # Saturday: the only working day

    def test_after_the_last_stage(self):
        self.assertEqual(self.level(2026, 12, 15), (3, 2, 2, False, "after"))
        self.assertEqual(self.level(2027, 6, 1), (3, 2, 2, False, "after"))

    def test_stage_dates_and_working_days(self):
        self.assertEqual(model.stage_dates(CFG, 1), (dt.date(2026, 11, 21), dt.date(2026, 12, 9)))
        self.assertEqual([model.is_workday(CFG, dt.date(2026, 11, d)) for d in range(21, 28)],
                         [True, True, True, True, True, False, False])  # Saturday to Friday
        self.assertEqual(model.workdays_between(CFG, dt.date(2026, 11, 21), dt.date(2026, 11, 27)), 5)
        self.assertEqual(model.workdays_between(CFG, dt.date(2026, 11, 27), dt.date(2026, 11, 21)), 0)

    def test_stage_number_from_a_milestone_title(self):
        self.assertEqual(model.stage_of_title("M3: سفارش"), 3)
        self.assertEqual(model.stage_of_title("Week 3: سفارش"), 3)      # the baseline v1 title
        self.assertEqual(model.stage_of_title("M0"), 0)
        for title in ("Phase 2: بعد از MVP", "Release 2", "MVP ready", "Mx", "", None):
            self.assertIsNone(model.stage_of_title(title), title)

    def test_tehran_date_near_midnight(self):
        late_utc = dt.datetime(2026, 11, 22, 21, 0, tzinfo=UTC)  # 00:30 on the 23rd in Tehran
        self.assertEqual(model.local_today(late_utc, CFG), dt.date(2026, 11, 23))


class IssueTests(unittest.TestCase):
    def test_flags(self):
        done = model.normalize_issue(issue(1, "W1-ORD-1: طرح", state="CLOSED", reason="COMPLETED", labels=["role:orders", "mentor-review"], owners=["a"]))
        cut = model.normalize_issue(issue(2, "W1-ORD-3: x", state="CLOSED", reason="NOT_PLANNED", milestone=None))
        r2 = model.normalize_issue(issue(3, "W1-PA-7: x", milestone="Release 2", labels=["release-2"]))
        open_ = model.normalize_issue(issue(4, "W1-WEB-1: x", labels=["role:web"]))
        self.assertTrue(done["done"] and done["planned"] and done["mentor_review"])
        self.assertEqual((done["task_id"], done["title"], done["role"], done["owners"]), ("W1-ORD-1", "طرح", "orders", ["a"]))
        self.assertTrue(cut["cut"] and not cut["planned"] and not cut["done"])
        self.assertTrue(r2["release2"] and not r2["planned"])
        self.assertTrue(open_["planned"] and not open_["done"])

    def test_cut_task_never_counts_as_done_even_with_a_milestone(self):
        t = model.normalize_issue(issue(5, "W2-WEB-5: x", state="CLOSED", reason="NOT_PLANNED", milestone="Week 2: x"))
        self.assertFalse(t["planned"] or t["done"])

    def test_stage_comes_from_the_milestone_title(self):
        for title, stage in (("M2: منو روی staging", 2), ("Week 2: منو", 2), ("Phase 2: بعد از MVP", None), ("Release 2", None), (None, None)):
            t = model.normalize_issue(issue(6, "W2-CORE-1: x", milestone=title))
            self.assertEqual(t["stage"], stage, title)
            self.assertEqual(t["planned"], stage is not None, title)  # a task outside M0 to M6 is not counted


class PullRequestTests(unittest.TestCase):
    def status(self, **kw):
        return model.normalize_pr(pr(1, **kw), CFG, NOW)["status"]

    def test_new_pr_waits_for_the_mentor(self):
        self.assertEqual(self.status(commits=["2026-11-22T09:00:00Z"], requested=["sobhanaz"]), "needs_mentor")

    def test_changes_requested_waits_for_the_author(self):
        reviews = [("sobhanaz", "CHANGES_REQUESTED", "2026-11-22T10:00:00Z")]
        self.assertEqual(self.status(commits=["2026-11-22T09:00:00Z"], reviews=reviews), "needs_author")

    def test_new_push_after_changes_requested_goes_back_to_the_mentor(self):
        reviews = [("sobhanaz", "CHANGES_REQUESTED", "2026-11-22T10:00:00Z")]
        self.assertEqual(self.status(commits=["2026-11-22T09:00:00Z", "2026-11-22T11:00:00Z"], reviews=reviews), "needs_mentor")

    def test_rerequest_goes_back_to_the_mentor(self):
        reviews = [("sobhanaz", "CHANGES_REQUESTED", "2026-11-22T10:00:00Z")]
        self.assertEqual(self.status(commits=["2026-11-22T09:00:00Z"], reviews=reviews, requested=["sobhanaz"]), "needs_mentor")

    def test_approved_and_approval_goes_stale_on_push(self):
        reviews = [("sobhanaz", "APPROVED", "2026-11-22T10:00:00Z")]
        self.assertEqual(self.status(commits=["2026-11-22T09:00:00Z"], reviews=reviews), "approved")
        self.assertEqual(self.status(commits=["2026-11-22T09:00:00Z", "2026-11-22T10:30:00Z"], reviews=reviews), "needs_mentor")

    def test_teammate_approval_does_not_count_for_the_mentor_gate(self):
        reviews = [("friend", "APPROVED", "2026-11-22T10:00:00Z")]
        p = model.normalize_pr(pr(1, commits=["2026-11-22T09:00:00Z"], reviews=reviews), CFG, NOW)
        self.assertEqual(p["status"], "needs_mentor")
        self.assertEqual(p["teammate"], [{"login": "friend", "state": "approved"}])

    def test_mentors_own_pr_is_not_waiting_for_the_mentor(self):
        p = model.normalize_pr(pr(7, author="sobhanaz", commits=["2026-11-22T09:00:00Z"]), CFG, NOW)
        self.assertEqual(p["status"], "mentor_own")

    def test_status_labels_follow_the_status_and_skip_the_mentors_own_pr(self):
        import actions
        prs = [model.normalize_pr(pr(7, author="sobhanaz"), CFG, NOW),
               model.normalize_pr(pr(8, commits=["2026-11-22T09:00:00Z"]), CFG, NOW)]
        prs[0]["labels"] = ["status:needs-mentor"]          # put there by an earlier version
        changes = {c["number"]: c for c in actions.label_changes(prs)}
        self.assertEqual(changes[7], {"number": 7, "add": [], "remove": ["status:needs-mentor"]})
        self.assertEqual(changes[8], {"number": 8, "add": ["status:needs-mentor"], "remove": []})

    def test_draft_merged_closed(self):
        self.assertEqual(self.status(draft=True), "draft")
        self.assertEqual(self.status(state="MERGED"), "merged")
        self.assertEqual(self.status(state="CLOSED"), "closed")

    def test_size_and_age(self):
        p = model.normalize_pr(pr(1, additions=300, deletions=150), CFG, NOW)
        self.assertTrue(p["big"])
        self.assertEqual(p["lines"], 450)
        self.assertEqual(p["age_days"], 0)

    def test_dismissed_mentor_review_is_ignored(self):
        reviews = [("sobhanaz", "APPROVED", "2026-11-22T10:00:00Z"), ("sobhanaz", "DISMISSED", "2026-11-22T10:05:00Z")]
        p = model.normalize_pr(pr(1, commits=["2026-11-22T09:00:00Z"], reviews=reviews), CFG, NOW)
        self.assertEqual((p["status"], p["mentor_state"]), ("needs_mentor", ""))


class LinkingAndCountsTests(unittest.TestCase):
    def build(self, issues, prs, reviews=None, milestones=()):
        raw = {"issues": issues, "prs": prs, "milestones": list(milestones), "roles": {}, "reviews_toml": reviews or {}}
        return model.build_status(raw, CFG, NOW)

    def test_pr_links_to_task_by_branch_and_sets_status(self):
        s = self.build([issue(6, "W1-ORD-1: طرح", labels=["role:orders"]), issue(7, "W1-ORD-2: x", labels=["role:orders"])],
                       [pr(92, commits=["2026-11-22T09:00:00Z"], branch="order/W1-ORD-1-order-data-model")])
        tasks = {t["task_id"]: t for g in s["this_stage"]["groups"] for t in g["tasks"]}
        self.assertEqual(tasks["W1-ORD-1"]["status"], "review")
        self.assertEqual(tasks["W1-ORD-1"]["prs"], [92])
        self.assertEqual(tasks["W1-ORD-2"]["status"], "open")  # no pull request for this one

    def test_task_is_in_progress_while_the_author_has_changes_to_make(self):
        reviews = [("sobhanaz", "CHANGES_REQUESTED", "2026-11-22T10:00:00Z")]
        s = self.build([issue(6, "W1-ORD-1: x", labels=["role:orders"])],
                       [pr(92, commits=["2026-11-22T09:00:00Z"], reviews=reviews, branch="order/W1-ORD-1-x")])
        task = s["this_stage"]["groups"][0]["tasks"][0]
        self.assertEqual(task["status"], "started")

    def test_closes_keyword_links_task(self):
        s = self.build([issue(12, "W1-WEB-1: x", labels=["role:web"])],
                       [pr(5, branch="misc", body="Closes #12", draft=True)])
        task = s["this_stage"]["groups"][0]["tasks"][0]
        self.assertEqual(task["status"], "started")

    def test_counts_ignore_cut_and_release2(self):
        issues = [issue(1, "W1-A-1: a", state="CLOSED", reason="COMPLETED"), issue(2, "W1-A-2: b"),
                  issue(3, "W1-A-3: c", state="CLOSED", reason="NOT_PLANNED"),
                  issue(4, "W1-A-4: d", milestone="Release 2", labels=["release-2"])]
        s = self.build(issues, [])
        self.assertEqual((s["level"]["planned"], s["level"]["done"], s["level"]["percent"]), (2, 1, 50))
        stage1 = next(m for m in s["milestones"] if m["n"] == 1)
        self.assertEqual((stage1["planned"], stage1["done"], stage1["open"], stage1["state"]), (2, 1, 1, "current"))

    def test_tasks_outside_m0_to_m6_are_not_counted(self):
        issues = [issue(1, "W1-A-1: a", milestone="M1: پایه"), issue(2, "W2-A-1: b", milestone="Phase 2: بعد از MVP"),
                  issue(3, "GL-1: c", milestone=None)]
        s = self.build(issues, [])
        self.assertEqual((s["level"]["planned"], s["level"]["done"]), (1, 0))

    def test_overdue_and_upcoming_milestones(self):
        s = self.build([issue(1, "W0-M-1: x", milestone="M0: x"), issue(9, "W3-A-1: x", milestone="M3: x")], [])
        states = {m["n"]: m["state"] for m in s["milestones"]}
        self.assertEqual(states[0], "overdue")   # due 20 Nov, still open
        self.assertEqual(states[1], "current")
        self.assertEqual(states[3], "upcoming")

    def test_the_config_dates_win_over_the_github_due_date(self):
        github = [{"title": "M1: پایه", "number": 2, "due_on": "2030-01-01T00:00:00Z"}]
        s = self.build([issue(1, "W1-A-1: a", milestone="M1: پایه")], [], milestones=github)
        m = next(m for m in s["milestones"] if m["n"] == 1)
        self.assertEqual((m["start"], m["due"]), ("2026-11-21", "2026-12-09"))
        self.assertEqual(m["url"], "https://github.com/x/y/milestone/2")  # the milestone is only used for its link

    def test_level_and_baseline_in_the_status(self):
        s = self.build([], [])
        lv = s["level"]
        self.assertEqual((lv["stage"], lv["day"], lv["days"], lv["stages"], lv["phase"]), (1, 2, 15, 3, "running"))
        self.assertEqual((lv["start"], lv["due"], lv["name_en"]), ("2026-11-21", "2026-12-09", "Stage 1"))
        self.assertEqual(s["baseline"], CFG["baseline"])
        self.assertEqual(s["this_stage"]["stage"], 1)

    def test_stage_review_counts(self):
        reviews = {"stage": [{"n": 1, "date": "2026-11-25", "decision": "partly",
                              "criteria": [{"fa": "الف", "en": "a", "status": "met"}, {"fa": "ب", "en": "b", "status": "not_met"}]}]}
        s = self.build([], [], reviews)
        r = next(m for m in s["milestones"] if m["n"] == 1)["review"]
        self.assertEqual((r["met"], r["total"], r["decision"]), (1, 2, "partly"))

    def test_groups_follow_role_order(self):
        s = self.build([issue(1, "W1-WEB-1: a", labels=["role:web"]), issue(2, "W1-PA-1: b", labels=["role:orders"]),
                        issue(3, "W1-CORE-1: c", labels=["role:menu"])], [])
        self.assertEqual([g["role"] for g in s["this_stage"]["groups"]], ["orders", "menu", "web"])

    def test_people_rows(self):
        s = self.build([issue(1, "W1-WEB-1: a", labels=["role:web"], owners=["Moh4mmadNSZ"]),
                        issue(2, "W1-WEB-2: b", state="CLOSED", reason="COMPLETED", labels=["role:web"], owners=["Moh4mmadNSZ"])],
                       [pr(8, author="Moh4mmadNSZ")])
        p = next(x for x in s["people"] if x["login"] == "Moh4mmadNSZ")
        self.assertEqual((p["tasks_open"], p["tasks_done"], p["prs_open"], p["role"]), (1, 1, 1, "web"))


class RenderTests(unittest.TestCase):
    """The page and the pinned issue are built from the status. These catch a renamed key before the workflow does."""

    def status(self, now=NOW):
        raw = {"issues": [issue(6, "W1-ORD-1: طرح", labels=["role:orders"], owners=["Moh4mmadNSZ"])],
               "prs": [pr(92, commits=["2026-11-22T09:00:00Z"])], "milestones": [], "roles": {}, "reviews_toml": REVIEWS}
        return model.build_status(raw, CFG, now)

    def test_page_says_stage_not_week(self):
        html = render_site.render_page(self.status(), CFG)
        fa, en = visible(html, "fa"), visible(html, "en")
        self.assertIn("مرحله‌ی ۱ از ۳، روز کاری ۲ از ۱۵.", fa)
        self.assertIn("Stage 1 of 3, working day 2 of 15.", en)
        self.assertIn("خط مبنای ۲ · پایان این مرحله: ۱۸ آذر · MVP آماده: ۲۳ آذر · تعهد: ۲۱ دی", fa)  # 2026-12-09, 12-14, 2027-01-11
        self.assertIn("Baseline 2 · This stage ends: 9 Dec · MVP ready: 14 Dec · Commitment: 11 Jan", en)
        self.assertIn("M1", fa)
        self.assertIn("مرحله‌ی جاری", fa)
        self.assertIn("Current stage", en)
        self.assertIn("کارهای این مرحله", fa)
        self.assertNotIn("هفته‌ی جاری", fa)
        self.assertNotIn("Week 1", en)

    def test_page_in_every_phase(self):
        for day in (dt.datetime(2026, 11, 1, 12, tzinfo=UTC),    # before the first stage
                    dt.datetime(2026, 11, 26, 12, tzinfo=UTC),   # a weekend day inside a stage
                    dt.datetime(2027, 3, 1, 12, tzinfo=UTC)):    # after the last stage
            self.assertIn("<h1", render_site.render_page(self.status(day), CFG))

    def test_pinned_issue(self):
        title, body, digest = render_issue.render_issue(self.status(), CFG)
        self.assertIn("**مرحله‌ی ۱ از ۳**", body)
        self.assertIn("روز کاری ۲ از ۱۵", body)
        self.assertIn("M1 · مرحله 1", body)
        self.assertIn("**English:** stage M1 of M3", body)
        self.assertEqual(len(digest), 12)


class ProductionConfigTests(unittest.TestCase):
    """The real config.toml and reviews.toml. A typo in a date or a status is found here, before a page is built from it."""
    stages = sorted(PROD["stages"], key=lambda s: s["n"])

    def test_stages_are_numbered_from_zero_without_gaps(self):
        self.assertEqual([s["n"] for s in self.stages], list(range(len(self.stages))))

    def test_each_stage_starts_the_day_after_the_previous_one_ends(self):
        for before, after in zip(self.stages, self.stages[1:]):
            self.assertEqual(dt.date.fromisoformat(after["start"]), dt.date.fromisoformat(before["due"]) + dt.timedelta(days=1),
                             f"M{after['n']} must start the day after M{before['n']} ends")

    def test_each_stage_has_a_name_a_goal_and_a_working_day(self):
        for s in self.stages:
            for key in ("fa", "en", "goal_fa", "goal_en"):
                self.assertTrue(s[key].strip(), f"M{s['n']} has no {key}")
            start, due = model.stage_dates(PROD, s["n"])
            self.assertGreaterEqual(model.workdays_between(PROD, start, due), 1, f"M{s['n']} has no working day")

    def test_baseline_dates(self):
        baseline = PROD["baseline"]
        self.assertEqual(baseline["mvp_ready"], self.stages[-1]["due"])  # the last stage is "MVP ready"
        self.assertLess(dt.date.fromisoformat(baseline["mvp_ready"]), dt.date.fromisoformat(baseline["commitment"]))

    def test_every_stage_has_a_review_with_valid_values(self):
        reviews = model.stage_reviews(REVIEWS)
        self.assertEqual(sorted(reviews), [s["n"] for s in self.stages])
        for n, r in reviews.items():
            self.assertGreaterEqual(r["total"], 1, f"M{n} has no criteria")
            self.assertIn(r["decision"], ("pending", "passed", "partly", "failed"), f"M{n}")
            for c in r["criteria"]:
                self.assertIn(c["status"], ("pending", "met", "not_met"), f"M{n}")
                self.assertTrue(c["fa"].strip() and c["en"].strip(), f"M{n} has a criterion without both languages")

    def test_the_real_config_builds_the_page_and_the_issue(self):
        raw = {"issues": [], "prs": [], "milestones": [], "roles": {}, "reviews_toml": REVIEWS}
        for day in (dt.date(2026, 12, 6), dt.date(2026, 12, 12), dt.date(2027, 3, 9), dt.date(2027, 4, 5)):
            status = model.build_status(raw, PROD, dt.datetime(day.year, day.month, day.day, 9, tzinfo=UTC))
            render_site.render_page(status, PROD)
            render_issue.render_issue(status, PROD)


class EventTests(unittest.TestCase):
    def snap(self, **prs):
        return {"prs": prs}

    def entry(self, state="open", requested=(), reviews=()):
        return {"state": state, "title": "T", "url": "u", "author": "a", "requested": list(requested), "reviews": list(reviews)}

    def test_first_run_announces_nothing(self):
        self.assertEqual(model.diff_events(None, self.snap(**{"1": self.entry()})), [])

    def test_new_pr_and_requested_reviewers(self):
        ev = model.diff_events(self.snap(), self.snap(**{"5": self.entry(requested=["sobhanaz"])}))
        self.assertEqual([(e["kind"], e["number"]) for e in ev], [("pr_opened", 5)])
        self.assertEqual(ev[0]["requested"], ["sobhanaz"])

    def test_review_decision_and_rerequest(self):
        prev = self.snap(**{"5": self.entry()})
        cur = self.snap(**{"5": self.entry(requested=["sobhanaz"], reviews=["sobhanaz|CHANGES_REQUESTED|2026-11-22T10:00:00Z"])})
        kinds = [e["kind"] for e in model.diff_events(prev, cur)]
        self.assertEqual(kinds, ["changes_requested", "review_requested"])

    def test_old_reviews_are_not_repeated(self):
        e = self.entry(reviews=["sobhanaz|APPROVED|2026-11-22T10:00:00Z"])
        self.assertEqual(model.diff_events(self.snap(**{"5": e}), self.snap(**{"5": e})), [])

    def test_comment_only_reviews_are_not_announced(self):
        prev = self.snap(**{"5": self.entry()})
        cur = self.snap(**{"5": self.entry(reviews=["sobhanaz|COMMENTED|2026-11-22T10:00:00Z"])})
        self.assertEqual(model.diff_events(prev, cur), [])

    def test_merged_and_closed(self):
        prev = self.snap(**{"5": self.entry(), "6": self.entry()})
        cur = self.snap(**{"5": self.entry(state="merged"), "6": self.entry(state="closed")})
        self.assertEqual([e["kind"] for e in model.diff_events(prev, cur)], ["merged", "closed"])

    def test_snapshot_roundtrip_is_stable(self):
        s = model.build_status({"issues": [], "prs": [pr(1, reviews=[("sobhanaz", "APPROVED", "2026-11-22T10:00:00Z")])],
                                "milestones": [], "roles": {}, "reviews_toml": {}}, CFG, NOW)
        snap = model.snapshot(s)
        self.assertEqual(model.diff_events(snap, snap), [])
        self.assertEqual(snap["prs"]["1"]["reviews"], ["sobhanaz|APPROVED|2026-11-22T10:00:00Z"])


if __name__ == "__main__":
    unittest.main()
