from pathlib import Path
import re
import sys

root = Path(__file__).resolve().parents[1]
errors = []
ids = sorted(p.name for p in (root / "lessons").iterdir() if p.is_dir())
if len(ids) != 21:
    errors.append(f"Expected 21 lessons, found {len(ids)}")
for i in ids:
    for path in [f"lessons/{i}/{n}.md" for n in ("LECTURE", "PRACTICE", "LAB", "CHECKPOINT")] + [f"work/{i}/README.md", f"examples/{i}/main.go"]:
        if not (root / path).is_file():
            errors.append(f"Missing {path}")
    if f"| [{i} —" not in (root / "PROGRESS.md").read_text():
        errors.append(f"Progress missing {i}")
for f in root.rglob("*.md"):
    s = f.read_text(encoding="utf-8")
    for target in re.findall(r"\]\(([^\s)]+)\)", s):
        if target.startswith(("http://", "https://", "#", "mailto:")):
            continue
        target = target.split("#", 1)[0]
        if target and not (f.parent / target).exists():
            errors.append(f"Broken link {f.relative_to(root)}: {target}")
skills = list((root / ".agents/skills").glob("*/SKILL.md"))
if len(skills) != 8:
    errors.append(f"Expected 8 skills, found {len(skills)}")
for f in skills:
    if not f.read_text().startswith(f"---\nname: {f.parent.name}\ndescription:"):
        errors.append(f"Invalid skill manifest: {f}")
if len(list((root / "exams").glob("BLOCK-*.md"))) != 5:
    errors.append("Expected five block exams")
if errors:
    print("\n".join(errors)); sys.exit(1)
print(f"OK: {len(ids)} lessons, {len(skills)} skills, 21 checkpoints, 5 block exams; local Markdown links checked.")
