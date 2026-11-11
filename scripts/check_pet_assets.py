"""Validate pet artwork and optionally enable complete actions in the shared manifest."""
import argparse
import json
from pathlib import Path

from PIL import Image

ROOT = Path(__file__).resolve().parents[1]
MANIFEST = ROOT / "internal/ai/pet_actions.json"


def validate(action):
    errors = []
    expected_size = None
    for i in range(1, action["frameCount"] + 1):
        path = ROOT / f"frontend/public/pet/animations/{action['id']}/frame_{i:03}.webp"
        if not path.is_file():
            errors.append(f"Missing: {path.relative_to(ROOT)}")
            continue
        try:
            with Image.open(path) as img:
                if img.size not in ((256, 256), (512, 512)):
                    errors.append(f"{action['id']}/{path.name}: expected 256x256 or 512x512, got {img.size}")
                if expected_size is not None and img.size != expected_size:
                    errors.append(f"{action['id']}/{path.name}: frame dimensions differ within this action")
                expected_size = img.size
                alpha = img.convert("RGBA").getchannel("A")
                low, high = alpha.getextrema()
                if low != 0 or high == 0:
                    errors.append(f"{action['id']}/{path.name}: expected a visible character on a transparent background")
        except OSError as exc:
            errors.append(f"{path.name}: {exc}")
    return errors


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--enable", nargs="+", metavar="ACTION", help="Validate then enable these actions; does not change files if validation fails")
    args = parser.parse_args()
    actions = json.loads(MANIFEST.read_text(encoding="utf-8"))
    by_id = {action["id"]: action for action in actions}
    ids = args.enable or [a["id"] for a in actions if a["enabled"]]
    errors = []
    for action_id in ids:
        if action_id not in by_id:
            errors.append(f"Unknown action: {action_id}")
        else:
            errors.extend(validate(by_id[action_id]))
    if errors:
        print("\n".join(errors))
        return 1
    if args.enable:
        for action_id in ids:
            by_id[action_id]["enabled"] = True
        MANIFEST.write_text(json.dumps(actions, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print("Validated: " + ", ".join(ids))
    pending = [a["id"] for a in actions if not a["enabled"]]
    if pending:
        print("Pending artwork: " + ", ".join(pending))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
