"""Read Python import statements without loading any application code."""

import ast
from importlib.util import resolve_name
import json
import sys


def argument(call, position, name):
    if position < len(call.args):
        return call.args[position]
    return next((kw.value for kw in call.keywords if kw.arg == name), None)


def literal(node):
    if isinstance(node, ast.Constant) and isinstance(node.value, str):
        return node.value
    return None


class Imports(ast.NodeVisitor):
    def __init__(self, package):
        self.package = package
        self.bindings = {"__import__": "__import__", "importlib": "importlib"}
        self.facts = []

    def record(self, node, target, members=()):
        self.facts.append({
            "Line": node.lineno,
            "Column": node.col_offset + 1,
            "Evidence": ast.unparse(node),
            "Target": target or "",
            "Members": members,
            "Dynamic": target is None,
        })

    def visit_Import(self, node):
        for alias in node.names:
            self.record(node, alias.name)
            root = alias.name.split(".")[0]
            self.bindings[alias.asname or root] = alias.name if alias.asname else root

    def visit_ImportFrom(self, node):
        target = resolve_name("." * node.level + (node.module or ""), self.package)
        self.record(node, target, [alias.name for alias in node.names])
        for alias in node.names:
            if alias.name != "*":
                self.bindings[alias.asname or alias.name] = target + "." + alias.name

    def visit_Name(self, node):
        if isinstance(node.ctx, (ast.Store, ast.Del)):
            self.bindings.pop(node.id, None)

    def visit_arg(self, node):
        self.bindings.pop(node.arg, None)
        self.generic_visit(node)

    def visit_FunctionDef(self, node):
        outer = self.bindings
        if not isinstance(node, ast.Lambda):
            outer.pop(node.name, None)
        self.bindings = outer.copy()
        self.generic_visit(node)
        self.bindings = outer

    visit_AsyncFunctionDef = visit_FunctionDef
    visit_Lambda = visit_FunctionDef
    visit_ClassDef = visit_FunctionDef

    def visit_Call(self, node):
        func = node.func
        if isinstance(func, ast.Name):
            name = self.bindings.get(func.id)
        elif isinstance(func, ast.Attribute) and isinstance(func.value, ast.Name):
            name = self.bindings.get(func.value.id, "") + "." + func.attr
        else:
            name = None
        if name in ("importlib.import_module", "__import__", "builtins.__import__"):
            self.dynamic_import(node, name)
        self.generic_visit(node)

    def dynamic_import(self, node, name):
        target = literal(argument(node, 0, "name"))
        members = []
        package = None
        if name == "importlib.import_module":
            base = argument(node, 1, "package")
            package = self.package if isinstance(base, ast.Name) and base.id == "__package__" else literal(base)
        elif target is not None:
            level = argument(node, 4, "level")
            if level is not None:
                depth = level.value if isinstance(level, ast.Constant) else None
                if isinstance(depth, int) and 0 <= depth <= len(self.package.split(".")):
                    target = "." * depth + target
                    package = self.package
                else:
                    target = None
            fromlist = argument(node, 3, "fromlist")
            if isinstance(fromlist, (ast.List, ast.Tuple)):
                members = [value for item in fromlist.elts if (value := literal(item))]
        if target and target.startswith("."):
            try:
                target = resolve_name(target, package)
            except ImportError:
                target = None
        self.record(node, target or None, members)


def collect(source):
    file = source["File"]
    try:
        with open(file, "rb") as stream:
            tree = ast.parse(stream.read(), filename=file)
        visitor = Imports(source["Package"])
        visitor.visit(tree)
        return sorted(visitor.facts, key=lambda fact: (fact["Line"], fact["Column"]))
    except (OSError, SyntaxError, ImportError, ValueError, RecursionError) as error:
        sys.exit(f"{file}: {error}")


json.dump([collect(source) for source in json.load(sys.stdin)], sys.stdout)
