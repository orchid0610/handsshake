import type { FileEntry } from "./types";

/** "3.2 KB", "42.8 MB": sizes the way the file list shows them. */
export function sizeLabel(bytes: number): string {
  if (bytes < 1000) return `${bytes} B`;
  const units = ["KB", "MB", "GB", "TB"];
  let v = bytes / 1000;
  let i = 0;
  while (v >= 1000 && i < units.length - 1) {
    v /= 1000;
    i++;
  }
  return `${v >= 100 ? v.toFixed(0) : v.toFixed(1)} ${units[i]}`;
}

/** "Jun 18, 09:32", or "Jun 18, 2023" when it is not from the last six months. */
export function dateLabel(unixSeconds: number, nowMs = Date.now()): string {
  const d = new Date(unixSeconds * 1000);
  const age = nowMs - d.getTime();
  const recent = age > -3_600_000 && age < 183 * 86_400_000;
  return recent
    ? d.toLocaleString(undefined, {
        month: "short",
        day: "numeric",
        hour: "2-digit",
        minute: "2-digit",
        hour12: false,
      })
    : d.toLocaleDateString(undefined, {
        month: "short",
        day: "numeric",
        year: "numeric",
      });
}

/** "3.2 MB/s" */
export function speedLabel(bytesPerSecond: number): string {
  return `${sizeLabel(bytesPerSecond)}/s`;
}

/** What kind of thing an entry is, for the details panel. */
export function kindLabel(e: FileEntry): string {
  if (e.isDir) return e.isSymlink ? "Link to folder" : "Folder";
  if (e.isSymlink) return "Symlink";
  const dot = e.name.lastIndexOf(".");
  if (dot <= 0 || dot === e.name.length - 1) return "File";
  return `${e.name.slice(dot + 1).toUpperCase()} file`;
}

/** Files that usually hold secrets get a warm colour, as in the design. */
export function isSensitive(name: string): boolean {
  const n = name.toLowerCase();
  return (
    n === ".env" ||
    n.startsWith(".env.") ||
    n.endsWith(".pem") ||
    n.endsWith(".key") ||
    n === "id_rsa" ||
    n === "id_ed25519"
  );
}

/** "0o644" style: the three octal digits of a permission value. */
export function octal(perm: number): string {
  return (perm & 0o777).toString(8).padStart(3, "0");
}

// ---- remote paths: always "/" separated, whatever system the app runs on ----

export function joinPath(dir: string, name: string): string {
  return dir === "/" ? `/${name}` : `${dir.replace(/\/+$/, "")}/${name}`;
}

export function parentOf(p: string): string {
  if (p === "/" || p === "") return "/";
  const i = p.replace(/\/+$/, "").lastIndexOf("/");
  return i <= 0 ? "/" : p.slice(0, i);
}

export interface Crumb {
  name: string;
  path: string;
}

/** "/var/www/acme" becomes root, var, www, acme: each with its own full path. */
export function crumbs(p: string): Crumb[] {
  const out: Crumb[] = [];
  let acc = "";
  for (const part of p.split("/").filter(Boolean)) {
    acc += "/" + part;
    out.push({ name: part, path: acc });
  }
  return out;
}

/** A name that is safe to use in one folder level. */
export function nameProblem(name: string): string {
  if (name.trim() === "") return "Enter a name.";
  if (name === "." || name === "..") return "That name is not allowed.";
  if (name.includes("/")) return "A name cannot contain “/”.";
  return "";
}