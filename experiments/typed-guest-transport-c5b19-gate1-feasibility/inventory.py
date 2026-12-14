"""Static inventory for the pinned ordinary build. Never load the images."""
import hashlib
from pathlib import Path
import re
import subprocess
import sys

BUILD = Path(sys.argv[1]).resolve(strict=True)
IMAGES = {
    "harness": "bc5dbff90d8c6a4b5a542c6484c0a6f8708b1aa6be1f6ea1ff2dd69379159621",
    "supervisor": "4f1dc22ebe1ee27313664d70129cf2a44df0d2b1ad64ab673ff0e9653aa23769",
    "fixture": "4a7d83931c926b4107d0b2c658df79ff1cbcbcce3e24241fe624956eb92328e7",
    "oracle": "41704a775b94a9a0d8f91b960cd306fda18dfa613422acab342472397bfec4a9",
}
EXPECTED = "6681c61984b96a0736b3e52e1647f932a86a811fc8d58d60e88051f778756e25"
pattern = re.compile(r"^\s*(?:0x[0-9A-Fa-f]+\s+)?(_+(?:wait|waitpid|wait3|wait4|waitid|signal|sigaction|sigignore|sigset|setrlimit)(?:\$\w+)?)\s")

for image, digest in IMAGES.items():
    p = BUILD / image
    if p.is_symlink() or not p.is_file() or hashlib.sha256(p.read_bytes()).hexdigest() != digest:
        raise SystemExit("unreviewed image " + image)


def read(name):
    arch = "arm64" if name in IMAGES else "arm64e"
    cmd = ["/usr/bin/dyld_info", "-arch", arch, "-uuid", "-dependents", "-inits", "-imports", name]
    result = subprocess.run(cmd, cwd=BUILD, capture_output=True, text=True, timeout=30)
    if result.returncode or result.stderr:
        print("unresolved", name)
        return "UNKNOWN", {}, None, set()
    prefix = f"{name} [{arch}]:\n"
    if not result.stdout.startswith(prefix):
        raise SystemExit("unexpected slice " + name)
    body, tail = result.stdout[len(prefix):].split("    -inits:\n")
    initializers, imports = tail.split("    -imports:\n")
    links = {}
    for row in body.split("attributes     load path\n")[1].splitlines():
        path = row[row.index("/"):]
        if not path.startswith(("/System/Library/", "/usr/lib/")) or ".." in Path(path).parts or "@" in row:
            raise SystemExit("unrecognized dependency")
        links[path] = "weak-link" in row
    hits = {m[1] for line in imports.splitlines() if (m := pattern.match(line))}
    return body, links, len(initializers.splitlines()), hits


graph = {}
pending = set(IMAGES)
while pending:
    name = min(pending)
    pending.remove(name)
    if len(graph) >= 2048:
        raise SystemExit("graph bound")
    graph[name] = read(name)
    pending.update(graph[name][1].keys() - graph.keys())

# Reconstruct the earlier four-root inventory including unresolved names.
raw = "".join(k + "\n" + graph[k][0] for k in sorted(graph))
if hashlib.sha256(raw.encode()).hexdigest() != EXPECTED:
    raise SystemExit("platform graph drift or incomplete readback")
print("static inventory", EXPECTED)


def reachable(root, weak):
    paths = {root: [root]}
    for_node = [root]
    while for_node:
        src = for_node.pop(0)
        for dst, optional in sorted(graph[src][1].items()):
            if dst not in paths and (weak or not optional):
                paths[dst] = paths[src] + [dst]
                for_node.append(dst)
    return paths


for parent in ("harness", "supervisor"):
    for weak in (False, True):
        paths = reachable(parent, weak)
        unknown = sorted(k for k in paths if graph[k][2] is None)
        init = sum(bool(graph[k][2]) for k in paths)
        print(parent, "including weak" if weak else "strong only", len(paths),
              "unresolved", len(unknown), "images listing initializers", init)
        for name in unknown:
            print("unresolved target", name)
        if not weak:
            print("path to Foundation", *next(p for k, p in paths.items() if k.endswith("/Foundation")))
            for name in sorted(paths):
                if graph[name][2] or graph[name][3]:
                    print(name, "initializers", graph[name][2], *sorted(graph[name][3]))
print("BLOCKED: imports and initializer counts cannot establish lifetime behavior.")
