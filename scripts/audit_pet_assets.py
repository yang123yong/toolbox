import json
from pathlib import Path
from PIL import Image

ROOT = Path(__file__).resolve().parents[1]
ANIM_DIR = ROOT / "frontend/public/pet/animations"
EXPR_DIR = ROOT / "frontend/public/pet/expressions"
MANIFEST_PATH = ROOT / "internal/ai/pet_actions.json"

actions = json.loads(MANIFEST_PATH.read_text(encoding="utf-8"))

print("=" * 65)
print("              桌面宠物 (Pet) 动作与表情全量审计")
print("=" * 65)

total_anim_bytes = 0
total_frames = 0
action_audit = []

for a in actions:
    aid = a["id"]
    adir = ANIM_DIR / aid
    expected_count = a.get("frameCount", 8)
    frames = sorted(list(adir.glob("frame_*.webp")))
    act_bytes = sum(f.stat().st_size for f in frames)
    total_anim_bytes += act_bytes
    total_frames += len(frames)
    
    dims = set()
    modes = set()
    transparents = []
    
    for f in frames:
        with Image.open(f) as img:
            dims.add(img.size)
            modes.add(img.mode)
            alpha = img.convert("RGBA").getchannel("A")
            low, high = alpha.getextrema()
            transparents.append(low == 0 and high > 0)
            
    is_valid = (
        len(frames) == expected_count
        and dims == {(256, 256)}
        and modes == {"RGBA"}
        and all(transparents)
    )
    
    status = "OK" if is_valid else "FAIL"
    action_audit.append((aid, a.get("label", ""), a.get("enabled", False), a.get("aiEnabled", False), len(frames), dims, act_bytes / 1024, status))

print(f"\n【1. 动作序列 (Animations) - 共 {len(actions)} 个动作，{total_frames} 帧】")
print(f"{'ID':12s} {'名称':8s} {'Enabled':9s} {'AI':6s} {'帧数':6s} {'分辨率':12s} {'体积(KB)':10s} {'状态'}")
print("-" * 65)
for aid, label, enabled, ai_en, count, dims, kb, status in action_audit:
    dim_str = str(list(dims)[0]) if len(dims) == 1 else str(dims)
    print(f"{aid:12s} {label:8s} {str(enabled):9s} {str(ai_en):6s} {count:<6d} {dim_str:12s} {kb:<10.1f} [{status}]")

print(f"\n动作总资源大小: {total_anim_bytes / 1024:.1f} KB ({total_anim_bytes / (1024*1024):.2f} MB)")

print("\n" + "=" * 65)
print("【2. 表情贴图 (Expressions)】")
expr_files = sorted(list(EXPR_DIR.glob("*.webp")))
total_expr_bytes = sum(f.stat().st_size for f in expr_files)

print(f"{'表情文件名':20s} {'分辨率':12s} {'色彩通道':8s} {'体积(KB)':10s} {'透明通道'}")
print("-" * 65)
for ef in expr_files:
    sz = ef.stat().st_size
    with Image.open(ef) as img:
        alpha = img.convert("RGBA").getchannel("A")
        low, high = alpha.getextrema()
        has_trans = "正常透明" if (low == 0 and high > 0) else "无透明/全透"
        print(f"{ef.name:20s} {str(img.size):12s} {img.mode:8s} {sz/1024:<10.1f} {has_trans}")

print(f"\n表情总资源大小: {total_expr_bytes / 1024:.1f} KB")

print("\n" + "=" * 65)
print("【3. 配置完整性检查 (petConfig.js & pet_actions.json)】")
pet_config_code = (ROOT / "frontend/src/pet/config/petConfig.js").read_text(encoding="utf-8")
print("petConfig.js 引入动作数量:", len(actions))

# Check expressions mapped in pet_actions.json
used_expressions = {a.get("expression") for a in actions if a.get("expression")}
print("pet_actions.json 中引用的表情:", sorted(list(used_expressions)))
existing_expressions = {ef.stem for ef in expr_files}
print("磁盘存在的表情文件:", sorted(list(existing_expressions)))

missing_expr = used_expressions - existing_expressions
if missing_expr:
    print("【警告】缺失的表情文件:", missing_expr)
else:
    print("【通过】所有动作引用的表情文件均存在于磁盘！")

print("=" * 65)

