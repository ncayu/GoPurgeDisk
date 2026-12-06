export namespace model {
	
	export class CleanHistory {
	    id: number;
	    taskType: string;
	    deleteMode: string;
	    fileCount: number;
	    freedBytes: number;
	    skippedCount: number;
	    createdAt: string;
	
	    static createFrom(source: any = {}) {
	        return new CleanHistory(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.taskType = source["taskType"];
	        this.deleteMode = source["deleteMode"];
	        this.fileCount = source["fileCount"];
	        this.freedBytes = source["freedBytes"];
	        this.skippedCount = source["skippedCount"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class CleanLog {
	    id: number;
	    historyId: number;
	    filePath: string;
	    fileSize: number;
	    status: string;
	    errorMsg?: string;
	
	    static createFrom(source: any = {}) {
	        return new CleanLog(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.historyId = source["historyId"];
	        this.filePath = source["filePath"];
	        this.fileSize = source["fileSize"];
	        this.status = source["status"];
	        this.errorMsg = source["errorMsg"];
	    }
	}
	export class CleanRequest {
	    taskType: string;
	    paths: string[];
	    toRecycleBin: boolean;
	    emptyRecycleBin: boolean;
	    delayRebootOnLocked: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CleanRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.taskType = source["taskType"];
	        this.paths = source["paths"];
	        this.toRecycleBin = source["toRecycleBin"];
	        this.emptyRecycleBin = source["emptyRecycleBin"];
	        this.delayRebootOnLocked = source["delayRebootOnLocked"];
	    }
	}
	export class CleanResult {
	    historyId: number;
	    successCount: number;
	    skippedCount: number;
	    failedCount: number;
	    freedBytes: number;
	    errors?: string[];
	
	    static createFrom(source: any = {}) {
	        return new CleanResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.historyId = source["historyId"];
	        this.successCount = source["successCount"];
	        this.skippedCount = source["skippedCount"];
	        this.failedCount = source["failedCount"];
	        this.freedBytes = source["freedBytes"];
	        this.errors = source["errors"];
	    }
	}
	export class CleanRule {
	    id: string;
	    category: string;
	    name: string;
	    description: string;
	    paths: string[];
	    patterns: string[];
	    exclude_patterns?: string[];
	    risk_level: string;
	    require_admin: boolean;
	    special_action?: string;
	
	    static createFrom(source: any = {}) {
	        return new CleanRule(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.category = source["category"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.paths = source["paths"];
	        this.patterns = source["patterns"];
	        this.exclude_patterns = source["exclude_patterns"];
	        this.risk_level = source["risk_level"];
	        this.require_admin = source["require_admin"];
	        this.special_action = source["special_action"];
	    }
	}
	export class DashboardStats {
	    totalFreedBytes: number;
	    totalCleanCount: number;
	    lastCleanAt: string;
	    isAdmin: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DashboardStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.totalFreedBytes = source["totalFreedBytes"];
	        this.totalCleanCount = source["totalCleanCount"];
	        this.lastCleanAt = source["lastCleanAt"];
	        this.isAdmin = source["isAdmin"];
	    }
	}
	export class DiskInfo {
	    drive: string;
	    label: string;
	    fileSystem: string;
	    driveType: string;
	    totalBytes: number;
	    freeBytes: number;
	    usedBytes: number;
	    usedPercent: number;
	
	    static createFrom(source: any = {}) {
	        return new DiskInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.drive = source["drive"];
	        this.label = source["label"];
	        this.fileSystem = source["fileSystem"];
	        this.driveType = source["driveType"];
	        this.totalBytes = source["totalBytes"];
	        this.freeBytes = source["freeBytes"];
	        this.usedBytes = source["usedBytes"];
	        this.usedPercent = source["usedPercent"];
	    }
	}
	export class FileSearchItem {
	    name: string;
	    dir: string;
	    path: string;
	    ext: string;
	    size: number;
	    modTime: number;
	    isDir: boolean;
	
	    static createFrom(source: any = {}) {
	        return new FileSearchItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.dir = source["dir"];
	        this.path = source["path"];
	        this.ext = source["ext"];
	        this.size = source["size"];
	        this.modTime = source["modTime"];
	        this.isDir = source["isDir"];
	    }
	}
	export class FileSearchRequest {
	    query: string;
	    drive: string;
	    filterType: string;
	    matchPath: boolean;
	    caseSensitive: boolean;
	    sortBy: string;
	    sortOrder: string;
	    limit: number;
	
	    static createFrom(source: any = {}) {
	        return new FileSearchRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.query = source["query"];
	        this.drive = source["drive"];
	        this.filterType = source["filterType"];
	        this.matchPath = source["matchPath"];
	        this.caseSensitive = source["caseSensitive"];
	        this.sortBy = source["sortBy"];
	        this.sortOrder = source["sortOrder"];
	        this.limit = source["limit"];
	    }
	}
	export class FileSearchResponse {
	    items: FileSearchItem[];
	    totalMatched: number;
	    elapsedMs: number;
	
	    static createFrom(source: any = {}) {
	        return new FileSearchResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], FileSearchItem);
	        this.totalMatched = source["totalMatched"];
	        this.elapsedMs = source["elapsedMs"];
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
	export class SearchIndexStatus {
	    indexed: boolean;
	    indexing: boolean;
	    totalItems: number;
	    totalFiles: number;
	    totalDirs: number;
	    indexedDrives: string[];
	    lastIndexedAt: string;
	    elapsedMs: number;
	
	    static createFrom(source: any = {}) {
	        return new SearchIndexStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.indexed = source["indexed"];
	        this.indexing = source["indexing"];
	        this.totalItems = source["totalItems"];
	        this.totalFiles = source["totalFiles"];
	        this.totalDirs = source["totalDirs"];
	        this.indexedDrives = source["indexedDrives"];
	        this.lastIndexedAt = source["lastIndexedAt"];
	        this.elapsedMs = source["elapsedMs"];
	    }
	}
	export class WhitelistItem {
	    id: number;
	    path: string;
	    note: string;
	    createdAt: string;
	
	    static createFrom(source: any = {}) {
	        return new WhitelistItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.path = source["path"];
	        this.note = source["note"];
	        this.createdAt = source["createdAt"];
	    }
	}

}

