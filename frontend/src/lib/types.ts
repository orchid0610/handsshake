export type VaultState = "none" | "locked" | "unlocked";

export interface HostInfo {
  id: string;
  name: string;
  address: string;
  user: string;
  auth: "password" | "key";
  keyPath: string;
  hasPassword: boolean;
  keyInVault: boolean;
  hasPassphrase: boolean;
  os: string;
  osLike: string;
  osName: string;
  lastUsed: number;
  jumpHostId: string;
}

export interface HostInput {
  id: string;
  name: string;
  address: string;
  user: string;
  auth: "password" | "key";
  password: string;
  keyPath: string;
  importKey: boolean;
  passphrase: string;
  clearPassphrase: boolean;
  jumpHostId: string;
}

export interface Settings {
  theme: string;
  fontFamily: "jetbrains-mono" | "system";
  fontWeight: 300 | 400 | 500;
  fontSize: number;
  lineHeight: number;
  cursorStyle: "block" | "bar" | "underline";
  cursorBlink: boolean;
  scrollback: number;
  autoLockMinutes: number;
  compactSpacing: boolean;
  showStatusBar: boolean;
  downloadDir: string; // absolute path; empty means the Downloads folder
}

export interface ImportCandidate {
  alias: string;
  address: string;
  user: string;
  keyPath: string;
  keyStatus: "ok" | "encrypted" | "missing" | "invalid" | "none";
  status: "new" | "exists" | "unsupported";
  note: string;
}

export interface ImportPreview {
  path: string;
  candidates: ImportCandidate[];
  warnings: string[];
}

export interface ConnectInfo {
  hostKeyType: string;
}

export interface Snippet {
  id: string;
  title: string;
  code: string;
}

export interface KeyInfo {
  id: string;
  name: string;
  source: "file" | "vault";
  path: string;
  type: string;
  fingerprint: string;
  encrypted: boolean;
  status: "ok" | "locked" | "missing" | "invalid";
  usedBy: string[];
}

export interface FileEntry {
  name: string;
  path: string; // absolute remote path
  size: number;
  mode: string; // e.g. "drwxr-xr-x"
  perm: number; // permission bits, e.g. 0o755
  modTime: number; // unix seconds
  isDir: boolean; // folders, and symlinks that point to a folder
  isSymlink: boolean;
  uid: number;
  gid: number;
}

export interface DiskUsage {
  total: number;
  free: number;
}

export interface SFTPInfo {
  home: string;
  hostKeyType: string;
}

export interface TransferInfo {
  id: string;
  name: string;
  direction: "download" | "upload";
  path: string; // local path for downloads, remote path for uploads
}

export type TransferState = "running" | "done" | "error" | "canceled";

export interface TransferEvent extends TransferInfo {
  sessionId: string;
  state: TransferState;
  done: number;
  total: number;
  speed: number; // bytes per second
  error?: string;
}

export interface UploadResult {
  started: TransferInfo[] | null;
  conflicts: string[] | null;
}