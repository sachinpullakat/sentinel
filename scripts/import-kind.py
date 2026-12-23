"""Load only amd64 manifests into the isolated sentinel-p3 nodes."""
import subprocess
import tempfile,sys

with tempfile.TemporaryFile() as archive:
    subprocess.run(["docker","image","save","--platform","linux/amd64",*(sys.argv[1:] or ["sentinel:local","postgres:16-alpine"])],stdout=archive,check=True)
    for node in ["sentinel-p3-worker","sentinel-p3-control-plane"]:
        archive.seek(0)
        subprocess.run(["docker","exec","-i",node,"ctr","-n","k8s.io","images","import","--platform","linux/amd64","-"],stdin=archive,check=True)
