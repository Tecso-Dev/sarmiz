"""Unit tests for scripts/status/check_baseline.py. Run: python3 -m unittest discover -s scripts/status/tests -v"""
import pathlib
import sys
import unittest

HERE = pathlib.Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parent))

import check_baseline  # noqa: E402

SCHEDULE = """# برنامه‌ی زمانی

## ۱. نقاط عطف

| # | نقطه‌ی عطف | برنامه | معیار | دروازه‌ی حامی |
|---|---|---|---|---|
| `M1` | پایه | ۱۹ دی ۱۴۰۵ (2027-01-09) | محیط محلی | `G1` |
| `M2` | منو روی staging | ۱۳ بهمن ۱۴۰۵ (2027-02-02) | `AC-2` | `G2` |
| `M6` | **MVP آماده** | **۱۸ اسفند ۱۴۰۵ (2027-03-09)** | `AC-10` | |
| | **تعهد برای `M6`** | **۱۶ فروردین ۱۴۰۶ (2027-04-05)** | با ذخیره‌ی ۳۰٪ | |

بعد از `M6`: بسته‌ی راه‌اندازی.

## ۴. سه سناریو

| سناریو | `M6` برنامه |
|---|---|
| خوش‌بینانه | ۲۱ بهمن ۱۴۰۵ (2027-02-10) |
| `M9` در یک جدول دیگر | ۱ تیر ۱۴۰۶ (2027-06-22) |
"""

CFG = {
    "baseline": {"version": 2, "mvp_ready": "2027-03-09", "commitment": "2027-04-05"},
    "stages": [{"n": 0, "due": "2026-12-11"}, {"n": 1, "due": "2027-01-09"}, {"n": 2, "due": "2027-02-02"}, {"n": 6, "due": "2027-03-09"}],
}


class CheckBaselineTests(unittest.TestCase):
    def test_reads_only_the_milestone_table(self):
        self.assertEqual(check_baseline.schedule_dates(SCHEDULE),
                         {"M1": "2027-01-09", "M2": "2027-02-02", "M6": "2027-03-09", "commitment": "2027-04-05"})

    def test_matching_dates_have_no_problems(self):
        self.assertEqual(check_baseline.compare(CFG, check_baseline.schedule_dates(SCHEDULE)), [])

    def test_a_different_date_is_reported_with_both_values(self):
        cfg = {**CFG, "stages": [{"n": 1, "due": "2027-01-16"}, {"n": 2, "due": "2027-02-02"}, {"n": 6, "due": "2027-03-09"}]}
        problems = check_baseline.compare(cfg, check_baseline.schedule_dates(SCHEDULE))
        self.assertEqual(len(problems), 1)
        self.assertIn("M1", problems[0])
        self.assertIn("2027-01-16", problems[0])
        self.assertIn("2027-01-09", problems[0])

    def test_a_missing_or_extra_milestone_is_reported(self):
        doc = check_baseline.schedule_dates(SCHEDULE)
        doc.pop("M2")
        doc["M3"] = "2027-02-28"
        problems = check_baseline.compare(CFG, doc)
        self.assertEqual(len(problems), 2)
        self.assertTrue(any("M2" in p and "not in the milestone table" in p for p in problems))
        self.assertTrue(any("M3" in p and "not in config.toml" in p for p in problems))

    def test_a_changed_commitment_is_reported(self):
        cfg = {**CFG, "baseline": {**CFG["baseline"], "commitment": "2027-04-12"}}
        problems = check_baseline.compare(cfg, check_baseline.schedule_dates(SCHEDULE))
        self.assertEqual(len(problems), 1)
        self.assertIn("commitment", problems[0])


if __name__ == "__main__":
    unittest.main()
