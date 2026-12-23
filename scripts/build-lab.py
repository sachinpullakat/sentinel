import pathlib, shutil, subprocess, tempfile, sys

with tempfile.TemporaryDirectory() as context:
    root = pathlib.Path(context)
    for pattern in ["*.go", "go.mod", "go.sum", "Makefile", "rules.yaml", "index.html", "schema.sql", "bpf/lab.c", "scripts/work.c"]:
        for path in pathlib.Path(".").glob(pattern):
            (root / path).parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(path, root / path)
    shutil.copyfile("deploy/Dockerfile.lab", root / "Dockerfile")
    subprocess.run(["docker", "build", "-q", "-t", sys.argv[1], context], check=True)
