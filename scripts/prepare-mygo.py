import pathlib
import shutil
import subprocess

subprocess.run(["go", "mod", "download", "github.com/egoist/mygo"], check=True)
module = pathlib.Path(subprocess.check_output(
    ["go", "list", "-m", "-f", "{{.Dir}}", "github.com/egoist/mygo"],
    text=True,
).strip())
build = pathlib.Path(".build").resolve()
local = build / "mygo"
shutil.copytree(module, local, dirs_exist_ok=True, copy_function=shutil.copyfile)
target = local / "ui/editor/diffview.go"
source = target.read_text()
before = "readOnly: old || !d.Editable"
if source.count(before) != 1:
    raise SystemExit("MyGo's Diff editor changed; review the two-sided editing patch.")
target.write_text(source.replace(before, "readOnly: !d.Editable"))
shutil.copyfile("go.mod", build / "editor.mod")
shutil.copyfile("go.sum", build / "editor.sum")
subprocess.run([
    "go", "mod", "edit", "-modfile=.build/editor.mod",
    f"-replace=github.com/egoist/mygo={local}",
], check=True)
