#!/usr/bin/env python3
"""Generate Go types (and optionally methods) from an Exness OpenAPI YAML.

Usage: generate.py <spec.yaml> <types.go> <package> [<methods.go> [<skip,...>]]
Run gofmt -w on the output files afterwards.
"""
import yaml, re, json, sys, os

SPECIAL = {"ID": "ID", "API": "API", "URL": "URL", "UID": "UID", "IB": "IB",
           "EXD": "EXD", "HMR": "HMR", "SLTP": "SLTP", "WS": "WS", "2FA": "TwoFactor"}

def pascal(s):
    parts = re.split(r'[^A-Za-z0-9]+', str(s))
    out = ""
    for p in parts:
        if not p: continue
        up = p.upper()
        if up in SPECIAL: out += SPECIAL[up]
        elif p.isupper() and len(p) > 1: out += p.capitalize()
        else: out += p[0].upper() + p[1:] if p[0].isalpha() else p
    return out or "Field"

def sanitize_type_name(name):
    return re.sub(r'[^A-Za-z0-9_]', '', name)

class Gen:
    def __init__(self, spec, skip=()):
        self.spec = spec
        self.schemas = spec["components"]["schemas"]
        self.skip = set(skip)
        self.blocks = {}          # type name -> go block text
        self.order = []
        self.in_progress = set()
        self.uses_time = False
        self.uses_json = False

    # ---------- registration ----------
    def register(self, name, block, schema_key=None):
        if name in self.blocks:
            return name
        self.blocks[name] = block
        self.order.append(name)
        return name

    def unique_name(self, base, schema):
        """Return base if free or same schema already registered, else suffixed."""
        if base not in self.blocks:
            return base
        if self.blocks.get(base + "__schema__") == json.dumps(schema, sort_keys=True, default=str):
            return base
        i = 2
        while f"{base}{i}" in self.blocks:
            i += 1
        return f"{base}{i}"

    # ---------- schema helpers ----------
    def ref_name(self, ref):
        return sanitize_type_name(ref.split("/")[-1])

    def resolve_ref_schema(self, ref):
        name = ref.split("/")[-1]
        return self.schemas.get(name, {})

    def merged_props(self, schema):
        """Collect (props dict, required set) across oneOf/anyOf/allOf variants."""
        props, required = {}, set(schema.get("required") or [])
        for k, pv in (schema.get("properties") or {}).items():
            props.setdefault(k, pv)
        variants = []
        for key in ("oneOf", "anyOf", "allOf"):
            if key in schema:
                variants = schema[key]
                break
        if not variants:
            return schema.get("properties", {}), set(schema.get("required") or [])
        for v in variants:
            if not isinstance(v, dict):
                continue
            if "$ref" in v:
                v = self.resolve_ref_schema(v["$ref"])
            if not isinstance(v, dict):
                continue
            if "properties" in v or v.get("type") == "object":
                for k, pv in (v.get("properties") or {}).items():
                    props.setdefault(k, pv)
                required |= set(v.get("required") or [])
            elif any(k in v for k in ("oneOf", "anyOf", "allOf")):
                p2, r2 = self.merged_props(v)
                for k, pv in p2.items():
                    props.setdefault(k, pv)
                required |= r2
        return props, required

    # ---------- type expression ----------
    def go_type(self, schema, ctx):
        """Return (go_type_expr, nullable)."""
        if not isinstance(schema, dict):
            return "any", False
        if "$ref" in schema:
            name = self.ref_name(schema["$ref"])
            self.ensure_named(name)
            return name, False
        if "allOf" in schema:
            subs = schema["allOf"]
            if len(subs) == 1 and "$ref" in subs[0]:
                name = self.ref_name(subs[0]["$ref"])
                self.ensure_named(name)
                return name, bool(schema.get("nullable"))
            name = self.ensure_struct(ctx, schema)
            return name, bool(schema.get("nullable"))
        for key in ("oneOf", "anyOf"):
            if key in schema:
                variants = schema[key]
                non_null = [v for v in variants if not (isinstance(v, dict) and v.get("type") == "null")]
                nullable = len(non_null) != len(variants)
                if len(non_null) == 1:
                    t, _ = self.go_type(non_null[0], ctx)
                    return t, nullable or bool(schema.get("nullable"))
                # union of object schemas -> merged struct
                if all(isinstance(v, dict) and ("$ref" in v or "properties" in v or v.get("type") == "object") for v in non_null):
                    name = self.ensure_struct(ctx, schema)
                    return name, nullable
                self.uses_json = True
                return "json.RawMessage", nullable
        t = schema.get("type")
        nullable = bool(schema.get("nullable"))
        if isinstance(t, list):
            non_null = [x for x in t if x != "null"]
            nullable = nullable or len(non_null) != len(t)
            t = non_null[0] if len(non_null) == 1 else None
            if t is None:
                return "any", nullable
        fmt = schema.get("format")
        if t == "string":
            if fmt == "date-time":
                self.uses_time = True
                return "time.Time", nullable
            return "string", nullable
        if t == "integer":
            return ("int64" if fmt == "int64" else "int"), nullable
        if t == "number":
            return "float64", nullable
        if t == "boolean":
            return "bool", nullable
        if t == "array":
            item_ctx = ctx + "Item"
            it, _ = self.go_type(schema.get("items") or {}, item_ctx)
            prefix = "[]" if not it.startswith("[]") else ""
            return prefix + it, nullable
        if t == "object" or "properties" in schema:
            if schema.get("properties"):
                return self.ensure_struct(ctx, schema), nullable
            addl = schema.get("additionalProperties")
            if isinstance(addl, dict):
                vt, _ = self.go_type(addl, ctx + "Value")
                return f"map[string]{vt}", nullable
            self.uses_json = True
            return "map[string]any", nullable
        if "properties" in schema:
            return self.ensure_struct(ctx, schema), nullable
        return "any", nullable

    def ensure_struct(self, name, schema):
        name = self.unique_name(name, {"props": sorted((schema.get("properties") or {}).keys())})
        if name in self.blocks:
            return name
        self.in_progress.add(name)
        props, required = self.merged_props(schema) if any(k in schema for k in ("oneOf", "anyOf", "allOf")) else ((schema.get("properties") or {}), set(schema.get("required") or []))
        lines = [f"type {name} struct {{"]
        seen = {}
        for prop, pschema in props.items():
            fname = pascal(prop)
            if fname[0].isdigit():
                fname = "N" + fname
            base = fname
            n = 2
            while fname in seen:
                fname = f"{base}{n}"; n += 1
            seen[fname] = prop
            expr, nullable = self.go_type(pschema, name + pascal(prop))
            is_req = prop in required
            ptr = ""
            if not is_req or nullable:
                if not (expr.startswith("[]") or expr.startswith("map[") or expr == "any" or expr == "json.RawMessage"):
                    ptr = "*"
            tag = prop if (is_req and not nullable) else prop + ",omitempty"
            lines.append(f'\t{fname} {ptr}{expr} `json:"{tag}"`')
        lines.append("}")
        self.in_progress.discard(name)
        self.register(name, "\n".join(lines))
        return name

    def ensure_named(self, name):
        if name in self.blocks or name in self.in_progress or name in self.skip:
            return name
        schema = self.schemas.get(name)
        if schema is None:
            self.register(name, f"type {name} string")
            return name
        self.in_progress.add(name)
        try:
            self._gen_named(name, schema)
        finally:
            self.in_progress.discard(name)
        return name

    def _gen_named(self, name, schema):
        enum = schema.get("enum")
        if enum and schema.get("type") == "string":
            lines = [f"type {name} string", "", "const ("]
            for v in enum:
                lines.append(f'\t{name}{pascal(v)} {name} = "{v}"')
            lines.append(")")
            self.register(name, "\n".join(lines)); return
        if enum and schema.get("type") == "integer":
            lines = [f"type {name} int", "", "const ("]
            named = re.findall(r"(?m)^-\s+(\d+):\s+([A-Z][A-Z0-9_]*)", schema.get("description") or "")
            bynum = {int(n): msg for n, msg in named}
            for v in enum:
                suffix = pascal(bynum[v]) if v in bynum else pascal(str(v))
                lines.append(f"\t{name}{suffix} {name} = {v}")
            lines.append(")")
            self.register(name, "\n".join(lines)); return
        if schema.get("type") == "integer":
            lines = [f"type {name} int"]
            m = re.findall(r"(?m)^-\s+(\d+):\s+([A-Z][A-Z0-9_]*)", schema.get("description") or "")
            if m:
                lines += ["", "const ("]
                seen = set()
                for num, msg in m:
                    cn = name + pascal(msg)
                    if cn in seen: continue
                    seen.add(cn)
                    lines.append(f"\t{cn} {name} = {num}")
                lines.append(")")
            self.register(name, "\n".join(lines)); return
        if any(k in schema for k in ("oneOf", "anyOf", "allOf")):
            subs = schema.get("allOf") or []
            non_null = [v for v in (schema.get("oneOf") or schema.get("anyOf") or []) if not (isinstance(v, dict) and v.get("type") == "null")]
            if len(subs) == 1 and "$ref" in subs[0]:
                rn = self.ref_name(subs[0]["$ref"]); self.ensure_named(rn)
                self.register(name, f"type {name} {rn}"); return
            if len(non_null) == 1 and not (schema.get("enum")):
                expr, _ = self.go_type(non_null[0], name)
                self.register(name, f"type {name} {expr}"); return
            # merged union struct (object variants)
            props, _ = self.merged_props(schema)
            if props:
                self.ensure_struct(name, schema); return
            self.uses_json = True
            self.register(name, f"type {name} json.RawMessage"); return
        t = schema.get("type")
        if t == "object" or "properties" in schema:
            if schema.get("properties"):
                self.ensure_struct(name, schema); return
            addl = schema.get("additionalProperties")
            if isinstance(addl, dict):
                vt, _ = self.go_type(addl, name + "Value")
                self.register(name, f"type {name} map[string]{vt}"); return
            self.register(name, f"type {name} struct{{}}"); return
        if t == "array":
            it, _ = self.go_type(schema.get("items") or {}, name + "Item")
            self.register(name, f"type {name} []{it.removeprefix('[]')}"); return
        expr, _ = self.go_type(schema, name)
        self.register(name, f"type {name} {expr}")

    def generate_all(self):
        for name in list(self.schemas):
            if name not in self.skip:
                self.ensure_named(name)
        out = "\n\n".join(self.blocks[n] for n in self.order)
        return out

# ---------- operations ----------
def resolve_param(gen, p):
    if isinstance(p, dict) and "$ref" in p:
        comp = gen.spec["components"]["parameters"]
        return comp[p["$ref"].split("/")[-1]]
    return p

def scalar_query_type(gen, schema, ctx):
    expr, nullable = gen.go_type(schema, ctx)
    return expr

def gen_methods(gen, pkg):
    lines = []
    specs = gen.spec
    for path, methods in (specs.get("paths") or {}).items():
        for method, op in methods.items():
            if method == "parameters":
                continue
            opid = op.get("operationId") or f"{method}_{path}"
            fname = pascal(opid[0].upper() + opid[1:]) if opid else "Call"
            # ensure first letter uppercase keeping rest
            fn = opid[0].upper() + opid[1:]
            params_raw = []
            items_level = methods.get("parameters") or []
            for p in list(items_level) + list(op.get("parameters") or []):
                params_raw.append(resolve_param(gen, p))
            path_params = [p for p in params_raw if p.get("in") == "path"]
            query_params = [p for p in params_raw if p.get("in") == "query"]
            # args
            args = ["ctx context.Context"]
            for p in path_params:
                expr, _ = gen.go_type(p.get("schema") or {"type": "string"}, fname + pascal(p["name"]))
                if expr.startswith("[]") or expr.startswith("map["):
                    expr = "string"
                args.append(f"{camel(p['name'])} {expr}")
            params_type = None
            if query_params:
                params_type = fname + "Params"
                # build struct manually
                fields = []
                for p in query_params:
                    expr, nullable = gen.go_type(p.get("schema") or {"type": "string"}, params_type + pascal(p["name"]))
                    _sch = p.get("schema") or {}
                    if _sch.get("type") == "array" and ((_sch.get("items") or {}).get("type") == "integer"):
                        expr = "[]int64"
                    ptr = "*" if not p.get("required") and not (expr.startswith("[]")) else ""
                    fields.append((pascal(p["name"]), ptr + expr, p))
                block = [f"type {params_type} struct {{"]
                meta = []
                for fname_f, ftype, p in fields:
                    tag = p["name"] if p.get("required") else p["name"] + ",omitempty"
                    block.append(f'\t{fname_f} {ftype} `json:"{tag}"`')
                    meta.append((fname_f, ftype, p))
                block.append("}")
                gen.register(params_type, "\n".join(block))
                args.append(f"params {params_type}")
            # body
            body_schema = (((op.get("requestBody") or {}).get("content") or {}).get("application/json") or {}).get("schema")
            body_type = None
            if body_schema is not None:
                if "$ref" in body_schema:
                    body_type = gen.ref_name(body_schema["$ref"]); gen.ensure_named(body_type)
                elif isinstance(body_schema, dict) and (body_schema.get("properties") or body_schema.get("type") == "object"):
                    body_type = gen.ensure_struct(fname + "Request", body_schema)
                else:
                    expr, _ = gen.go_type(body_schema, fname + "Request")
                    body_type = fname + "Request"
                    gen.register(body_type, f"type {body_type} {expr}")
                args.append(f"req {body_type}")
            # response
            resp_schema = None
            for code in sorted(op.get("responses") or {}):
                if str(code).startswith("2"):
                    r = op["responses"][code]
                    if "$ref" in r:
                        # components/responses ref
                        rname = r["$ref"].split("/")[-1]
                        r = specs["components"]["responses"][rname]
                    resp_schema = (((r.get("content") or {}).get("application/json") or {}).get("schema"))
                    if resp_schema is not None:
                        break
            ret_type = None
            if resp_schema is not None:
                if "$ref" in resp_schema:
                    ret_type = gen.ref_name(resp_schema["$ref"]); gen.ensure_named(ret_type)
                elif isinstance(resp_schema, dict) and (resp_schema.get("properties") or resp_schema.get("type") == "object"):
                    ret_type = gen.ensure_struct(fname + "Response", resp_schema)
                else:
                    expr, _ = gen.go_type(resp_schema, fname + "Response")
                    ret_type = fname + "Response"
                    gen.register(ret_type, f"type {ret_type} {expr}")
            # path expr
            path_expr = build_path(path, path_params)
            lines.append(f"// {fn} calls {method.upper()} {path}.")
            sig_ret = f"(*{ret_type}, error)" if ret_type else "error"
            lines.append(f"func (c *Client) {fn}({', '.join(args)}) {sig_ret} {{")
            if query_params:
                lines.append("\tq := url.Values{}")
                for fname_f, ftype, p in meta:
                    lines.append(query_stmt(p, f"params.{fname_f}"))
            req_fields = [f'Method: "{method.upper()}"', f"Path: {path_expr}"]
            if query_params:
                req_fields.append("Query: q")
            if body_type:
                req_fields.append("Body: req")
            req_fields.append("Partnership: true")
            if ret_type:
                lines.append("\tvar out " + ret_type)
                lines.append(f'\terr := c.c.Do(ctx, exness.Request{{{", ".join(req_fields)}}}, &out)')
                lines.append("\tif err != nil { return nil, err }")
                lines.append("\treturn &out, nil")
            else:
                lines.append(f'\treturn c.c.Do(ctx, exness.Request{{{", ".join(req_fields)}}}, nil)')
            lines.append("}")
            lines.append("")
    return "\n".join(lines)

def camel(name):
    p = pascal(name)
    return p[0].lower() + p[1:]

def build_path(path, path_params):
    segs = path.split("{")
    expr = '"' + segs[0] + '"'
    for seg in segs[1:]:
        pname, rest = seg.split("}", 1)
        arg = camel(pname)
        p = next((x for x in path_params if x["name"] == pname), {})
        st = ((p.get("schema") or {}).get("type"))
        if st == "integer":
            conv = f"strconv.FormatInt(int64({arg}), 10)"
        elif st == "number":
            conv = f"strconv.FormatFloat({arg}, 'f', -1, 64)"
        else:
            conv = f"url.PathEscape({arg})"
        expr += " + " + conv
        if rest:
            expr += f' + "{rest}"'
    return expr

def query_stmt(p, expr):
    name = p["name"]
    schema = p.get("schema") or {}
    t = schema.get("type")
    req = bool(p.get("required"))
    if t == "array":
        items = schema.get("items") or {}
        it = items.get("type", "string")
        if it == "integer":
            return f'\taddQueryInt64Slice(q, "{name}", {expr})'
        if it == "number":
            return f'\taddQueryFloat64Slice(q, "{name}", {expr})'
        return f'\taddQueryStringSlice(q, "{name}", {expr})'
    if not req:
        deref = "*" + expr
        if t == "integer":
            return f'\tif {expr} != nil {{ addQueryInt64(q, "{name}", int64({deref})) }}'
        if t == "number":
            return f'\tif {expr} != nil {{ addQueryFloat64(q, "{name}", {deref}) }}'
        if t == "boolean":
            return f'\tif {expr} != nil {{ addQueryBool(q, "{name}", {deref}) }}'
        return f'\tif {expr} != nil {{ addQueryString(q, "{name}", string({deref})) }}' if False else f'\tif {expr} != nil {{ addQueryString(q, "{name}", {deref}) }}'
    if t == "integer":
        return f'\taddQueryInt64(q, "{name}", int64({expr}))'
    if t == "number":
        return f'\taddQueryFloat64(q, "{name}", {expr})'
    if t == "boolean":
        return f'\taddQueryBool(q, "{name}", {expr})'
    return f'\taddQueryString(q, "{name}", {expr})'

def main():
    yaml_path, out_types, pkg = sys.argv[1], sys.argv[2], sys.argv[3]
    methods_path = sys.argv[4] if len(sys.argv) > 4 else ""
    skip = set(sys.argv[5].split(",")) if len(sys.argv) > 5 and sys.argv[5] else set()
    spec = yaml.safe_load(open(yaml_path))
    gen = Gen(spec, skip=skip)
    title = spec["info"]["title"]
    version = spec["info"]["version"]
    header = (f"// Code generated from docs/openapi/{os.path.basename(yaml_path)} ({title} v{version}). DO NOT EDIT.\n"
              f"// Regenerate by re-running the generator against the OpenAPI file.\n\npackage {pkg}\n")
    if methods_path:
        methods_text = gen_methods(gen, pkg)
    types_text = gen.generate_all()
    # imports for types, computed after both passes use flags
    imports = []
    if gen.uses_time: imports.append('"time"')
    if gen.uses_json: imports.append('"encoding/json"')
    imp = ("\nimport (\n" + "\n".join("\t"+i for i in sorted(imports)) + "\n)\n") if imports else ""
    with open(out_types, "w") as f:
        f.write(header + imp + "\n" + types_text + "\n")
    if methods_path:
        # stdlib group, blank line, then the module itself (goimports layout)
        mimports = ['"context"', '"net/url"', '"strconv"', '', 'exness "github.com/doko89/exness-go"']
        mhead = (f"// Code generated from docs/openapi/{os.path.basename(yaml_path)} ({title} v{version}). DO NOT EDIT.\n\n"
                 f"package {pkg}\n\nimport (\n" + "\n".join(("\t"+i) if i else "" for i in mimports) + "\n)\n\n")
        with open(methods_path, "w") as f:
            f.write(mhead + methods_text)

if __name__ == "__main__":
    main()
