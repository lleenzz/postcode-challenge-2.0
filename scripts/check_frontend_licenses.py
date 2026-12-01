"""Check the license recorded for every shipped and development npm package."""
import json
from pathlib import Path


allowed = {
    "0BSD", "Apache-2.0", "BlueOak-1.0.0", "BSD-2-Clause", "BSD-3-Clause",
    "CC-BY-4.0", "ISC", "MIT", "MPL-2.0", "OFL-1.1", "Python-2.0",
}
lock = Path(__file__).resolve().parents[1] / "frontend" / "package-lock.json"
packages = json.loads(lock.read_text(encoding="utf-8"))["packages"]
unknown = [
    f"{name}: {item.get('license', 'missing license')}"
    for name, item in packages.items() if name and item.get("license") not in allowed
]
if unknown:
    raise SystemExit("\n".join(unknown))
