import { api, errText, events } from "../api";
import { joinPath, parentOf } from "../files";
import type {
  DiskUsage,
  FileEntry,
  HostInfo,
  TransferEvent,
  TransferInfo,
} from "../types";
import { app } from "./app.svelte";

export type SftpStatus = "idle" | "connecting" | "connected" | "closed";
export type SortKey = "name" | "size" | "modTime";
export type SftpDialog =
  | { kind: "mkdir" }
  | { kind: "rename"; entry: FileEntry }
  | { kind: "chmod"; entry: FileEntry };

/**
 * Everything the SFTP page shows. It lives here, not in the page, so leaving
 * the page (or switching to a terminal) never drops the connection.
 */
class SftpStore {
  status = $state<SftpStatus>("idle");
  error = $state(""); // why the last connect failed, or why the connection closed
  host = $state<HostInfo | null>(null);

  home = $state("/");
  cwd = $state("/");
  entries = $state<FileEntry[]>([]);
  loading = $state(false);
  usage = $state<DiskUsage | null>(null);

  filter = $state("");
  sortKey = $state<SortKey>("name");
  sortDir = $state<1 | -1>(1);

  selected = $state<string[]>([]); // paths
  cursor = $state(""); // the row keyboard navigation is on
  private anchor = ""; // where a shift-click range starts

  history = $state<string[]>([]); // folders to go back to
  transfers = $state<TransferEvent[]>([]);
  dialog = $state<SftpDialog | null>(null);

  private sessionId = "";
  private counter = 0;
  private navToken = 0; // the newest listing wins when several overlap
  private unsubClosed: (() => void) | undefined;
  private started = false;

  /** Folders first (always), then the chosen order. */
  view = $derived.by(() => {
    const q = this.filter.trim().toLowerCase();
    const list = q
      ? this.entries.filter((e) => e.name.toLowerCase().includes(q))
      : [...this.entries];
    const key = this.sortKey;
    const dir = this.sortDir;
    const byName = (a: FileEntry, b: FileEntry) =>
      a.name.localeCompare(b.name, undefined, {
        sensitivity: "base",
        numeric: true,
      });
    list.sort((a, b) => {
      if (a.isDir !== b.isDir) return a.isDir ? -1 : 1;
      let c = 0;
      if (key === "size") c = a.size - b.size;
      else if (key === "modTime") c = a.modTime - b.modTime;
      else c = byName(a, b);
      if (c === 0) c = byName(a, b);
      return c * dir;
    });
    return list;
  });

  selectedEntries = $derived(
    this.entries.filter((e) => this.selected.includes(e.path)),
  );
  /** The one selected item the details panel describes, if exactly one is selected. */
  current = $derived(
    this.selectedEntries.length === 1 ? this.selectedEntries[0] : null,
  );
  activeTransfers = $derived(
    this.transfers.filter((t) => t.state === "running").length,
  );
  connected = $derived(this.status === "connected");

  /** Call once at startup: transfer progress arrives as app-wide events. */
  init() {
    if (this.started) return;
    this.started = true;
    events.on("sftp:transfer", (ev: TransferEvent) => this.onTransfer(ev));
  }

  // ---- connection ----

  async connect(host: HostInfo) {
    await this.disconnect();
    const id = `f${++this.counter}`;
    this.sessionId = id;
    this.host = host;
    this.status = "connecting";
    this.error = "";
    this.unsubClosed = events.on(`sftp:closed:${id}`, () => this.onClosed(id));

    try {
      const info = await api.sftpOpen(id, host.id);
      if (this.sessionId !== id) {
        api.sftpClose(id).catch(() => {}); // the user moved on while we were connecting
        return;
      }
      this.status = "connected";
      this.home = info.home;
      this.cwd = ""; // so the first listing counts as a move
      if (!(await this.load(info.home, false))) this.cwd = info.home;
    } catch (e) {
      if (this.sessionId !== id) return;
      this.unsubClosed?.();
      this.unsubClosed = undefined;
      this.sessionId = "";
      this.status = "idle";
      this.host = null;
      this.error = errText(e);
    }
  }

  async connectById(hostId: string) {
    const h = app.hosts.find((x) => x.id === hostId);
    if (h) await this.connect(h);
  }

  async reconnect() {
    if (this.host) await this.connect(this.host);
  }

  async disconnect() {
    const id = this.sessionId;
    this.unsubClosed?.();
    this.unsubClosed = undefined;
    this.sessionId = "";
    this.status = "idle";
    this.error = "";
    this.host = null;
    this.entries = [];
    this.selected = [];
    this.history = [];
    this.usage = null;
    this.filter = "";
    this.dialog = null;
    this.loading = false;
    this.navToken++;
    if (id) await api.sftpClose(id).catch(() => {});
  }

  private onClosed(id: string) {
    if (id !== this.sessionId) return;
    this.status = "closed";
    this.error = "The connection to the server was lost.";
    this.loading = false;
  }

  // ---- navigation ----

  /** Lists a folder and, if that works, makes it the current one. */
  async load(path: string, push = true): Promise<boolean> {
    const id = this.sessionId;
    if (!id) return false;
    const mine = ++this.navToken;
    this.loading = true;
    try {
      const list = (await api.sftpList(id, path)) ?? [];
      if (mine !== this.navToken || id !== this.sessionId) return false;

      const moved = path !== this.cwd;
      if (moved && push && this.cwd) this.history.push(this.cwd);
      this.cwd = path;
      this.entries = list;
      if (moved) {
        this.selected = [];
        this.cursor = "";
        this.anchor = "";
        this.filter = "";
      } else {
        this.selected = this.selected.filter((p) =>
          list.some((e) => e.path === p),
        );
      }
      this.loadUsage(id, path);
      return true;
    } catch (e) {
      if (mine === this.navToken && id === this.sessionId) {
        app.toast("error", errText(e));
      }
      return false;
    } finally {
      if (mine === this.navToken) this.loading = false;
    }
  }

  /** Free space is optional: servers without the extension just show no bar. */
  private loadUsage(id: string, path: string) {
    api
      .sftpDiskUsage(id, path)
      .then((u) => {
        if (id === this.sessionId && path === this.cwd) this.usage = u;
      })
      .catch(() => {
        if (id === this.sessionId && path === this.cwd) this.usage = null;
      });
  }

  navigate(path: string) {
    return this.load(path, true);
  }
  refresh() {
    return this.load(this.cwd, false);
  }
  goHome() {
    return this.navigate(this.home);
  }
  up() {
    if (this.cwd !== "/") return this.navigate(parentOf(this.cwd));
  }
  async goBack() {
    const prev = this.history[this.history.length - 1];
    if (prev === undefined) return;
    if (await this.load(prev, false)) this.history.pop();
  }
  open(e: FileEntry) {
    if (e.isDir) return this.navigate(e.path);
  }

  setSort(key: SortKey) {
    if (this.sortKey === key) this.sortDir = this.sortDir === 1 ? -1 : 1;
    else {
      this.sortKey = key;
      this.sortDir = 1;
    }
  }

  // ---- selection ----

  select(e: FileEntry, mods: { ctrl: boolean; shift: boolean }) {
    this.cursor = e.path;
    const list = this.view;
    if (mods.shift && this.anchor) {
      const a = list.findIndex((x) => x.path === this.anchor);
      const b = list.findIndex((x) => x.path === e.path);
      if (a >= 0 && b >= 0) {
        const [lo, hi] = a < b ? [a, b] : [b, a];
        this.selected = list.slice(lo, hi + 1).map((x) => x.path);
        return;
      }
    }
    if (mods.ctrl) {
      this.selected = this.selected.includes(e.path)
        ? this.selected.filter((p) => p !== e.path)
        : [...this.selected, e.path];
    } else {
      this.selected = [e.path];
    }
    this.anchor = e.path;
  }

  /** Arrow keys: move the selection up or down the visible list. */
  step(delta: 1 | -1, shift: boolean) {
    const list = this.view;
    if (list.length === 0) return;
    const i = list.findIndex((x) => x.path === this.cursor);
    const next =
      i < 0
        ? delta > 0
          ? 0
          : list.length - 1
        : Math.min(list.length - 1, Math.max(0, i + delta));
    this.select(list[next], { ctrl: false, shift });
  }

  selectAll() {
    this.selected = this.view.map((e) => e.path);
  }
  clearSelection() {
    this.selected = [];
  }

  // ---- changes on the server ----

  private async attempt(op: () => Promise<unknown>): Promise<boolean> {
    try {
      await op();
      return true;
    } catch (e) {
      app.toast("error", errText(e));
      return false;
    }
  }

  async mkdir(name: string) {
    const ok = await this.attempt(() =>
      api.sftpMkdir(this.sessionId, joinPath(this.cwd, name)),
    );
    if (ok) await this.refresh();
    return ok;
  }

  async rename(e: FileEntry, name: string) {
    if (name === e.name) return true;
    const ok = await this.attempt(() =>
      api.sftpRename(this.sessionId, e.path, joinPath(parentOf(e.path), name)),
    );
    if (ok) {
      this.selected = [];
      await this.refresh();
    }
    return ok;
  }

  async chmod(e: FileEntry, perm: number) {
    const ok = await this.attempt(() =>
      api.sftpChmod(this.sessionId, e.path, perm),
    );
    if (ok) await this.refresh();
    return ok;
  }

  /** Asks first: deleting on a server cannot be undone. */
  askRemove(list: FileEntry[]) {
    if (list.length === 0) return;
    const one = list.length === 1 ? list[0] : null;
    let message =
      "These items will be deleted from the server, along with everything inside any folders. This cannot be undone.";
    if (one?.isSymlink) {
      message = `The link “${one.name}” will be deleted. What it points to is not touched.`;
    } else if (one?.isDir) {
      message = `The folder “${one.name}” and everything inside it will be deleted from the server. This cannot be undone.`;
    } else if (one) {
      message = `“${one.name}” will be deleted from the server. This cannot be undone.`;
    }
    app.confirm = {
      title: one
        ? `Delete ${one.isDir && !one.isSymlink ? "folder" : "file"}?`
        : `Delete ${list.length} items?`,
      message,
      action: "Delete",
      run: () => void this.removeNow(list),
    };
  }

  private async removeNow(list: FileEntry[]) {
    const id = this.sessionId;
    let failed = 0;
    for (const e of list) {
      try {
        await api.sftpRemove(id, e.path);
      } catch (err) {
        failed++;
        app.toast("error", `${e.name}: ${errText(err)}`);
      }
    }
    if (id !== this.sessionId) return;
    this.selected = [];
    await this.refresh();
    if (failed === 0) {
      app.toast(
        "success",
        list.length === 1 ? "Deleted" : `Deleted ${list.length} items`,
      );
    }
  }

  async copyPath(e: FileEntry) {
    try {
      await navigator.clipboard.writeText(e.path);
      app.toast("success", "Path copied");
    } catch {
      app.toast("error", "Could not copy the path automatically.");
    }
  }

  // ---- transfers ----

  async download(list: FileEntry[]) {
    const id = this.sessionId;
    for (const e of list) {
      try {
        this.addPlaceholder(await api.sftpDownload(id, e.path));
      } catch (err) {
        app.toast("error", `${e.name}: ${errText(err)}`);
      }
    }
  }

  async pickAndUpload(folder: boolean) {
    try {
      const paths = await api.sftpPickUpload(folder);
      if (paths && paths.length > 0) await this.upload(paths, false);
    } catch (e) {
      app.toast("error", errText(e));
    }
  }

  async upload(paths: string[], overwrite: boolean) {
    const id = this.sessionId;
    if (!id) return;
    try {
      const res = await api.sftpUploadPaths(id, this.cwd, paths, overwrite);
      const clashes = res.conflicts ?? [];
      if (clashes.length > 0 && !overwrite) {
        const names = clashes.slice(0, 3).map((n) => `“${n}”`);
        const more = clashes.length > 3 ? ` and ${clashes.length - 3} more` : "";
        app.confirm = {
          title:
            clashes.length === 1
              ? "Replace existing item?"
              : `Replace ${clashes.length} existing items?`,
          message: `${names.join(", ")}${more} already ${clashes.length === 1 ? "exists" : "exist"} in this folder on the server. Uploading will replace ${clashes.length === 1 ? "it" : "them"}.`,
          action: "Replace",
          run: () => void this.upload(paths, true),
        };
        return;
      }
      for (const t of res.started ?? []) this.addPlaceholder(t);
    } catch (e) {
      app.toast("error", errText(e));
    }
  }

  cancelTransfer(id: string) {
    api.sftpCancel(id).catch(() => {});
  }

  clearFinished() {
    this.transfers = this.transfers.filter((t) => t.state === "running");
  }

  /** Shows a transfer at once; real progress events then replace it. */
  private addPlaceholder(info: TransferInfo) {
    if (this.transfers.some((t) => t.id === info.id)) return;
    this.transfers.unshift({
      ...info,
      sessionId: this.sessionId,
      state: "running",
      done: 0,
      total: 0,
      speed: 0,
    });
  }

  private onTransfer(ev: TransferEvent) {
    const i = this.transfers.findIndex((t) => t.id === ev.id);
    if (i >= 0) this.transfers[i] = ev;
    else this.transfers.unshift(ev);

    if (ev.state === "error") {
      app.toast("error", `${ev.name}: ${ev.error ?? "transfer failed"}`);
    }
    // a finished upload into the folder on screen should appear in the list
    if (
      ev.state === "done" &&
      ev.direction === "upload" &&
      ev.sessionId === this.sessionId &&
      parentOf(ev.path) === this.cwd
    ) {
      void this.refresh();
    }
  }

  // ---- dialogs ----

  openDialog(d: SftpDialog) {
    this.dialog = d;
  }
  closeDialog() {
    this.dialog = null;
  }
}

export const sftp = new SftpStore();