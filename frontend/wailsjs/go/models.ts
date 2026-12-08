export namespace app {
	
	export class ConnectInfo {
	    hostKeyType: string;
	
	    static createFrom(source: any = {}) {
	        return new ConnectInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hostKeyType = source["hostKeyType"];
	    }
	}
	export class HostInfo {
	    id: string;
	    name: string;
	    address: string;
	    user: string;
	    auth: string;
	    keyPath: string;
	    hasPassword: boolean;
	    keyInVault: boolean;
	    hasPassphrase: boolean;
	    os: string;
	    osLike: string;
	    osName: string;
	    lastUsed: number;
	    jumpHostId: string;
	
	    static createFrom(source: any = {}) {
	        return new HostInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.address = source["address"];
	        this.user = source["user"];
	        this.auth = source["auth"];
	        this.keyPath = source["keyPath"];
	        this.hasPassword = source["hasPassword"];
	        this.keyInVault = source["keyInVault"];
	        this.hasPassphrase = source["hasPassphrase"];
	        this.os = source["os"];
	        this.osLike = source["osLike"];
	        this.osName = source["osName"];
	        this.lastUsed = source["lastUsed"];
	        this.jumpHostId = source["jumpHostId"];
	    }
	}
	export class HostInput {
	    id: string;
	    name: string;
	    address: string;
	    user: string;
	    auth: string;
	    password: string;
	    keyPath: string;
	    importKey: boolean;
	    passphrase: string;
	    clearPassphrase: boolean;
	    jumpHostId: string;
	
	    static createFrom(source: any = {}) {
	        return new HostInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.address = source["address"];
	        this.user = source["user"];
	        this.auth = source["auth"];
	        this.password = source["password"];
	        this.keyPath = source["keyPath"];
	        this.importKey = source["importKey"];
	        this.passphrase = source["passphrase"];
	        this.clearPassphrase = source["clearPassphrase"];
	        this.jumpHostId = source["jumpHostId"];
	    }
	}
	export class SFTPInfo {
	    home: string;
	    hostKeyType: string;
	
	    static createFrom(source: any = {}) {
	        return new SFTPInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.home = source["home"];
	        this.hostKeyType = source["hostKeyType"];
	    }
	}
	export class TransferInfo {
	    id: string;
	    name: string;
	    direction: string;
	    path: string;
	
	    static createFrom(source: any = {}) {
	        return new TransferInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.direction = source["direction"];
	        this.path = source["path"];
	    }
	}
	export class UploadResult {
	    started: TransferInfo[];
	    conflicts: string[];
	
	    static createFrom(source: any = {}) {
	        return new UploadResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.started = this.convertValues(source["started"], TransferInfo);
	        this.conflicts = source["conflicts"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace hostimport {
	
	export class Candidate {
	    alias: string;
	    address: string;
	    user: string;
	    keyPath: string;
	    keyStatus: string;
	    status: string;
	    note: string;
	
	    static createFrom(source: any = {}) {
	        return new Candidate(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.alias = source["alias"];
	        this.address = source["address"];
	        this.user = source["user"];
	        this.keyPath = source["keyPath"];
	        this.keyStatus = source["keyStatus"];
	        this.status = source["status"];
	        this.note = source["note"];
	    }
	}
	export class Preview {
	    path: string;
	    candidates: Candidate[];
	    warnings: string[];
	
	    static createFrom(source: any = {}) {
	        return new Preview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.candidates = this.convertValues(source["candidates"], Candidate);
	        this.warnings = source["warnings"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace keyinfo {
	
	export class Key {
	    id: string;
	    name: string;
	    source: string;
	    path: string;
	    type: string;
	    fingerprint: string;
	    encrypted: boolean;
	    status: string;
	    usedBy: string[];
	
	    static createFrom(source: any = {}) {
	        return new Key(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.source = source["source"];
	        this.path = source["path"];
	        this.type = source["type"];
	        this.fingerprint = source["fingerprint"];
	        this.encrypted = source["encrypted"];
	        this.status = source["status"];
	        this.usedBy = source["usedBy"];
	    }
	}

}

export namespace settings {
	
	export class Settings {
	    theme: string;
	    fontFamily: string;
	    fontWeight: number;
	    fontSize: number;
	    lineHeight: number;
	    cursorStyle: string;
	    cursorBlink: boolean;
	    scrollback: number;
	    compactSpacing: boolean;
	    showStatusBar: boolean;
	    autoLockMinutes: number;
	    downloadDir: string;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.theme = source["theme"];
	        this.fontFamily = source["fontFamily"];
	        this.fontWeight = source["fontWeight"];
	        this.fontSize = source["fontSize"];
	        this.lineHeight = source["lineHeight"];
	        this.cursorStyle = source["cursorStyle"];
	        this.cursorBlink = source["cursorBlink"];
	        this.scrollback = source["scrollback"];
	        this.compactSpacing = source["compactSpacing"];
	        this.showStatusBar = source["showStatusBar"];
	        this.autoLockMinutes = source["autoLockMinutes"];
	        this.downloadDir = source["downloadDir"];
	    }
	}

}

export namespace sshconn {
	
	export class DiskUsage {
	    total: number;
	    free: number;
	
	    static createFrom(source: any = {}) {
	        return new DiskUsage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.total = source["total"];
	        this.free = source["free"];
	    }
	}
	export class FileEntry {
	    name: string;
	    path: string;
	    size: number;
	    mode: string;
	    perm: number;
	    modTime: number;
	    isDir: boolean;
	    isSymlink: boolean;
	    uid: number;
	    gid: number;
	
	    static createFrom(source: any = {}) {
	        return new FileEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.size = source["size"];
	        this.mode = source["mode"];
	        this.perm = source["perm"];
	        this.modTime = source["modTime"];
	        this.isDir = source["isDir"];
	        this.isSymlink = source["isSymlink"];
	        this.uid = source["uid"];
	        this.gid = source["gid"];
	    }
	}

}

export namespace vault {
	
	export class Snippet {
	    id: string;
	    title: string;
	    code: string;
	
	    static createFrom(source: any = {}) {
	        return new Snippet(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.code = source["code"];
	    }
	}

}

