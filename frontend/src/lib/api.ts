import * as Go from "../../wailsjs/go/app/App";
import { EventsOn } from "../../wailsjs/runtime/runtime";
import type {
  HostInfo,
  HostInput,
  VaultState,
  Settings,
  ImportPreview,
  ConnectInfo,
  Snippet,
  KeyInfo,
  FileEntry,
  DiskUsage,
  SFTPInfo,
  TransferInfo,
  UploadResult,
} from "./types";

/** Wails rejects with a plain string; turn anything into readable text. */
export function errText(e: unknown): string {
  if (typeof e === "string") return e;
  if (e instanceof Error) return e.message;
  return String(e);
}

export const api = {
  vaultState: () => Go.VaultState() as Promise<VaultState>,
  createVault: (password: string) => Go.CreateVault(password),
  unlock: (password: string) => Go.Unlock(password),
  recover: (recoveryKey: string, newPassword: string) =>
    Go.RecoverVault(recoveryKey, newPassword),
  lock: () => Go.LockVault(),

  listHosts: () => Go.ListHosts() as Promise<HostInfo[]>,
  saveHost: (h: HostInput) => Go.SaveHost(h as any),
  deleteHost: (id: string) => Go.DeleteHost(id),
  pickKeyFile: () => Go.PickKeyFile(),

  connect: (id: string, hostId: string, cols: number, rows: number) =>
    Go.Connect(id, hostId, cols, rows) as unknown as Promise<ConnectInfo>,
  latency: (id: string) => Go.Latency(id),
  write: (id: string, data: string) => Go.Write(id, data),
  resize: (id: string, cols: number, rows: number) => Go.Resize(id, cols, rows),
  disconnect: (id: string) => Go.Disconnect(id),
  answerHostKey: (promptId: string, trust: boolean) =>
    Go.AnswerHostKey(promptId, trust),
  getSettings: () => Go.GetSettings() as unknown as Promise<Settings>,
  saveSettings: (s: Settings) =>
    Go.SaveSettings(s as any) as unknown as Promise<Settings>,
  changePassword: (current: string, next: string) =>
    Go.ChangePassword(current, next),
  pickConfigFile: () => Go.PickConfigFile(),
  previewImport: (path: string) =>
    Go.PreviewSSHConfig(path) as unknown as Promise<ImportPreview>,
  importHosts: (path: string, aliases: string[], copyKeys: boolean) =>
    Go.ImportHosts(path, aliases, copyKeys),
  listSnippets: () => Go.ListSnippets() as unknown as Promise<Snippet[]>,
  saveSnippet: (id: string, title: string, code: string) =>
    Go.SaveSnippet(id, title, code),
  deleteSnippet: (id: string) => Go.DeleteSnippet(id),
  listKeys: () => Go.ListKeys() as unknown as Promise<KeyInfo[]>,

  sftpOpen: (id: string, hostId: string) =>
    Go.SFTPOpen(id, hostId) as unknown as Promise<SFTPInfo>,
  sftpClose: (id: string) => Go.SFTPClose(id),
  sftpList: (id: string, dir: string) =>
    Go.SFTPList(id, dir) as unknown as Promise<FileEntry[]>,
  sftpDiskUsage: (id: string, dir: string) =>
    Go.SFTPDiskUsage(id, dir) as unknown as Promise<DiskUsage>,
  sftpMkdir: (id: string, path: string) => Go.SFTPMkdir(id, path),
  sftpRename: (id: string, from: string, to: string) =>
    Go.SFTPRename(id, from, to),
  sftpChmod: (id: string, path: string, perm: number) =>
    Go.SFTPChmod(id, path, perm),
  sftpRemove: (id: string, path: string) => Go.SFTPRemove(id, path),
  sftpDownload: (id: string, remotePath: string) =>
    Go.SFTPDownload(id, remotePath) as unknown as Promise<TransferInfo>,
  sftpPickUpload: (folder: boolean) =>
    Go.SFTPPickUpload(folder) as unknown as Promise<string[] | null>,
  sftpUploadPaths: (
    id: string,
    remoteDir: string,
    localPaths: string[],
    overwrite: boolean,
  ) =>
    Go.SFTPUploadPaths(
      id,
      remoteDir,
      localPaths,
      overwrite,
    ) as unknown as Promise<UploadResult>,
  sftpCancel: (transferId: string) => Go.SFTPCancel(transferId),
};

export const events = { on: EventsOn };