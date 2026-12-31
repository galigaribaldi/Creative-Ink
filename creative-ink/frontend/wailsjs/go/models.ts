export namespace ci {
	
	export class SubcommandInfo {
	    syntax: string;
	    description: string;
	    completion: string;
	
	    static createFrom(source: any = {}) {
	        return new SubcommandInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.syntax = source["syntax"];
	        this.description = source["description"];
	        this.completion = source["completion"];
	    }
	}
	export class CommandInfo {
	    name: string;
	    usage: string;
	    description: string;
	    requiresTrust: boolean;
	    subcommands: SubcommandInfo[];
	
	    static createFrom(source: any = {}) {
	        return new CommandInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.usage = source["usage"];
	        this.description = source["description"];
	        this.requiresTrust = source["requiresTrust"];
	        this.subcommands = this.convertValues(source["subcommands"], SubcommandInfo);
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

export namespace config {
	
	export class Entry {
	    id: string;
	    type: string;
	    default: any;
	    scopes: string[];
	    description: string;
	    values?: string[];
	    value: any;
	    scope: string;
	
	    static createFrom(source: any = {}) {
	        return new Entry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.type = source["type"];
	        this.default = source["default"];
	        this.scopes = source["scopes"];
	        this.description = source["description"];
	        this.values = source["values"];
	        this.value = source["value"];
	        this.scope = source["scope"];
	    }
	}

}

export namespace core {
	
	export class AgentMemory {
	    agent: string;
	    source: string;
	    files: number;
	    bytes: number;
	
	    static createFrom(source: any = {}) {
	        return new AgentMemory(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.agent = source["agent"];
	        this.source = source["source"];
	        this.files = source["files"];
	        this.bytes = source["bytes"];
	    }
	}
	export class CompletionCitation {
	    key: string;
	    type: string;
	    title: string;
	    file: string;
	    line: number;
	
	    static createFrom(source: any = {}) {
	        return new CompletionCitation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.type = source["type"];
	        this.title = source["title"];
	        this.file = source["file"];
	        this.line = source["line"];
	    }
	}
	export class CompletionCommand {
	    name: string;
	    args: number;
	
	    static createFrom(source: any = {}) {
	        return new CompletionCommand(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.args = source["args"];
	    }
	}
	export class CompletionLabel {
	    name: string;
	    file: string;
	    line: number;
	
	    static createFrom(source: any = {}) {
	        return new CompletionLabel(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.file = source["file"];
	        this.line = source["line"];
	    }
	}
	export class CompletionIndex {
	    labels: CompletionLabel[];
	    citations: CompletionCitation[];
	    commands: CompletionCommand[];
	    environments: string[];
	    truncated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CompletionIndex(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.labels = this.convertValues(source["labels"], CompletionLabel);
	        this.citations = this.convertValues(source["citations"], CompletionCitation);
	        this.commands = this.convertValues(source["commands"], CompletionCommand);
	        this.environments = source["environments"];
	        this.truncated = source["truncated"];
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
	
	export class ExternalRef {
	    file: string;
	    line: number;
	    ref: string;
	    exists: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ExternalRef(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.file = source["file"];
	        this.line = source["line"];
	        this.ref = source["ref"];
	        this.exists = source["exists"];
	    }
	}
	export class FileNode {
	    name: string;
	    path: string;
	    isDir: boolean;
	    editable: boolean;
	    children?: FileNode[];
	
	    static createFrom(source: any = {}) {
	        return new FileNode(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.isDir = source["isDir"];
	        this.editable = source["editable"];
	        this.children = this.convertValues(source["children"], FileNode);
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
	export class LocationNotice {
	    id: string;
	    level: string;
	    title: string;
	    text: string;
	    steps: string[];
	
	    static createFrom(source: any = {}) {
	        return new LocationNotice(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.level = source["level"];
	        this.title = source["title"];
	        this.text = source["text"];
	        this.steps = source["steps"];
	    }
	}
	export class OriginRef {
	    file: string;
	    line: number;
	
	    static createFrom(source: any = {}) {
	        return new OriginRef(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.file = source["file"];
	        this.line = source["line"];
	    }
	}
	export class LatexmkrcHints {
	    file: string;
	    engine: string;
	    engineFrom: string;
	    shellEscape: boolean;
	    bibtexUse: number;
	    biber: boolean;
	    outDir: string;
	    auxDir: string;
	    forceMode: boolean;
	
	    static createFrom(source: any = {}) {
	        return new LatexmkrcHints(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.file = source["file"];
	        this.engine = source["engine"];
	        this.engineFrom = source["engineFrom"];
	        this.shellEscape = source["shellEscape"];
	        this.bibtexUse = source["bibtexUse"];
	        this.biber = source["biber"];
	        this.outDir = source["outDir"];
	        this.auxDir = source["auxDir"];
	        this.forceMode = source["forceMode"];
	    }
	}
	export class ImportPreview {
	    canceled: boolean;
	    id: string;
	    source: string;
	    file: string;
	    inPlaceSingle: boolean;
	    proposedName: string;
	    files: number;
	    bytes: number;
	    hasGit: boolean;
	    gitRoot: string;
	    gitFiles: number;
	    gitBytes: number;
	    documents: string[];
	    documentCount: number;
	    collection: boolean;
	    mainCandidates: string[];
	    externalRefs: ExternalRef[];
	    externalRefCount: number;
	    notUtf8: string[];
	    symlinks: string[];
	    rcFiles: string[];
	    rcHints?: LatexmkrcHints;
	    exactFiles: number;
	    exactBytes: number;
	    excluded: string[];
	    excludedCount: number;
	    excludedHidden: boolean;
	    agentMemories: AgentMemory[];
	    sensitive: string[];
	    sensitiveCount: number;
	    sensitiveBytes: number;
	    originRefs: OriginRef[];
	    originRefCount: number;
	    hasLfs: boolean;
	    freeBytes: number;
	    large: boolean;
	    canCopy: boolean;
	    copyBlocked: string;
	    notices: LocationNotice[];
	
	    static createFrom(source: any = {}) {
	        return new ImportPreview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.canceled = source["canceled"];
	        this.id = source["id"];
	        this.source = source["source"];
	        this.file = source["file"];
	        this.inPlaceSingle = source["inPlaceSingle"];
	        this.proposedName = source["proposedName"];
	        this.files = source["files"];
	        this.bytes = source["bytes"];
	        this.hasGit = source["hasGit"];
	        this.gitRoot = source["gitRoot"];
	        this.gitFiles = source["gitFiles"];
	        this.gitBytes = source["gitBytes"];
	        this.documents = source["documents"];
	        this.documentCount = source["documentCount"];
	        this.collection = source["collection"];
	        this.mainCandidates = source["mainCandidates"];
	        this.externalRefs = this.convertValues(source["externalRefs"], ExternalRef);
	        this.externalRefCount = source["externalRefCount"];
	        this.notUtf8 = source["notUtf8"];
	        this.symlinks = source["symlinks"];
	        this.rcFiles = source["rcFiles"];
	        this.rcHints = this.convertValues(source["rcHints"], LatexmkrcHints);
	        this.exactFiles = source["exactFiles"];
	        this.exactBytes = source["exactBytes"];
	        this.excluded = source["excluded"];
	        this.excludedCount = source["excludedCount"];
	        this.excludedHidden = source["excludedHidden"];
	        this.agentMemories = this.convertValues(source["agentMemories"], AgentMemory);
	        this.sensitive = source["sensitive"];
	        this.sensitiveCount = source["sensitiveCount"];
	        this.sensitiveBytes = source["sensitiveBytes"];
	        this.originRefs = this.convertValues(source["originRefs"], OriginRef);
	        this.originRefCount = source["originRefCount"];
	        this.hasLfs = source["hasLfs"];
	        this.freeBytes = source["freeBytes"];
	        this.large = source["large"];
	        this.canCopy = source["canCopy"];
	        this.copyBlocked = source["copyBlocked"];
	        this.notices = this.convertValues(source["notices"], LocationNotice);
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
	
	
	
	export class OutlineItem {
	    level: number;
	    kind: string;
	    title: string;
	    starred: boolean;
	    file: string;
	    line: number;
	
	    static createFrom(source: any = {}) {
	        return new OutlineItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.level = source["level"];
	        this.kind = source["kind"];
	        this.title = source["title"];
	        this.starred = source["starred"];
	        this.file = source["file"];
	        this.line = source["line"];
	    }
	}
	export class Outline {
	    root: string;
	    items: OutlineItem[];
	    missing: string[];
	    truncated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Outline(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.root = source["root"];
	        this.items = this.convertValues(source["items"], OutlineItem);
	        this.missing = source["missing"];
	        this.truncated = source["truncated"];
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
	
	export class OutputChunk {
	    runId: number;
	    data: string;
	    offset: number;
	    next: number;
	    size: number;
	    done: boolean;
	    dropped: number;
	
	    static createFrom(source: any = {}) {
	        return new OutputChunk(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.runId = source["runId"];
	        this.data = source["data"];
	        this.offset = source["offset"];
	        this.next = source["next"];
	        this.size = source["size"];
	        this.done = source["done"];
	        this.dropped = source["dropped"];
	    }
	}
	export class ProjectWarning {
	    kind: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new ProjectWarning(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.message = source["message"];
	    }
	}
	export class ProjectHealth {
	    folder: string;
	    warnings: ProjectWarning[];
	    files: number;
	    texFiles: number;
	    largestFile: string;
	    largestBytes: number;
	    largestLines: number;
	    imageCalls: number;
	    imageBytes: number;
	    truncated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ProjectHealth(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.folder = source["folder"];
	        this.warnings = this.convertValues(source["warnings"], ProjectWarning);
	        this.files = source["files"];
	        this.texFiles = source["texFiles"];
	        this.largestFile = source["largestFile"];
	        this.largestBytes = source["largestBytes"];
	        this.largestLines = source["largestLines"];
	        this.imageCalls = source["imageCalls"];
	        this.imageBytes = source["imageBytes"];
	        this.truncated = source["truncated"];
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
	export class ProjectInfo {
	    name: string;
	    path: string;
	    mainFile: string;
	    // Go type: time
	    modified: any;
	
	    static createFrom(source: any = {}) {
	        return new ProjectInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.mainFile = source["mainFile"];
	        this.modified = this.convertValues(source["modified"], null);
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
	export class ProjectLocation {
	    kind: string;
	    folder: string;
	    gitRoot: string;
	    syncService: string;
	    collection: boolean;
	    documents: number;
	    notices: LocationNotice[];
	
	    static createFrom(source: any = {}) {
	        return new ProjectLocation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.folder = source["folder"];
	        this.gitRoot = source["gitRoot"];
	        this.syncService = source["syncService"];
	        this.collection = source["collection"];
	        this.documents = source["documents"];
	        this.notices = this.convertValues(source["notices"], LocationNotice);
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
	
	export class SearchMatch {
	    line: number;
	    column: number;
	    length: number;
	    preview: string;
	    start: number;
	    end: number;
	
	    static createFrom(source: any = {}) {
	        return new SearchMatch(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.line = source["line"];
	        this.column = source["column"];
	        this.length = source["length"];
	        this.preview = source["preview"];
	        this.start = source["start"];
	        this.end = source["end"];
	    }
	}
	export class SearchFileResult {
	    path: string;
	    rel: string;
	    matches: SearchMatch[];
	
	    static createFrom(source: any = {}) {
	        return new SearchFileResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.rel = source["rel"];
	        this.matches = this.convertValues(source["matches"], SearchMatch);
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
	
	export class SearchQuery {
	    text: string;
	    caseSensitive: boolean;
	    wholeWord: boolean;
	    regex: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SearchQuery(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.text = source["text"];
	        this.caseSensitive = source["caseSensitive"];
	        this.wholeWord = source["wholeWord"];
	        this.regex = source["regex"];
	    }
	}
	export class SearchResult {
	    files: SearchFileResult[];
	    total: number;
	    truncated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SearchResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.files = this.convertValues(source["files"], SearchFileResult);
	        this.total = source["total"];
	        this.truncated = source["truncated"];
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
	export class TemplateInfo {
	    name: string;
	    path: string;
	    source: string;
	
	    static createFrom(source: any = {}) {
	        return new TemplateInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.source = source["source"];
	    }
	}
	export class WordCount {
	    root: string;
	    words: number;
	    files: number;
	    truncated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new WordCount(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.root = source["root"];
	        this.words = source["words"];
	        this.files = source["files"];
	        this.truncated = source["truncated"];
	    }
	}

}

export namespace main {
	
	export class ActiveDocument {
	    compileTarget: string;
	    affectsBuild: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ActiveDocument(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.compileTarget = source["compileTarget"];
	        this.affectsBuild = source["affectsBuild"];
	    }
	}
	export class ImportOptions {
	    id: string;
	    name: string;
	    mainFile: string;
	    includeGit: boolean;
	    mode: string;
	    includeSensitive: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ImportOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.mainFile = source["mainFile"];
	        this.includeGit = source["includeGit"];
	        this.mode = source["mode"];
	        this.includeSensitive = source["includeSensitive"];
	    }
	}
	export class WorkspaceState {
	    location: core.ProjectLocation;
	    compileTarget: string;
	    singleFile: string;
	    needsSetup: boolean;
	    needsStart: boolean;
	    repositoryPath: string;
	    canceled: boolean;
	    folderPath: string;
	    filePath: string;
	    texFilePath: string;
	    mainFilePath: string;
	    autoCompile: boolean;
	    tree: core.FileNode;
	    truncated: boolean;
	    trustStatus: string;
	    trustFiles: string[];
	
	    static createFrom(source: any = {}) {
	        return new WorkspaceState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.location = this.convertValues(source["location"], core.ProjectLocation);
	        this.compileTarget = source["compileTarget"];
	        this.singleFile = source["singleFile"];
	        this.needsSetup = source["needsSetup"];
	        this.needsStart = source["needsStart"];
	        this.repositoryPath = source["repositoryPath"];
	        this.canceled = source["canceled"];
	        this.folderPath = source["folderPath"];
	        this.filePath = source["filePath"];
	        this.texFilePath = source["texFilePath"];
	        this.mainFilePath = source["mainFilePath"];
	        this.autoCompile = source["autoCompile"];
	        this.tree = this.convertValues(source["tree"], core.FileNode);
	        this.truncated = source["truncated"];
	        this.trustStatus = source["trustStatus"];
	        this.trustFiles = source["trustFiles"];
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
	export class MoveResult {
	    state: WorkspaceState;
	    from: string;
	    to: string;
	
	    static createFrom(source: any = {}) {
	        return new MoveResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.state = this.convertValues(source["state"], WorkspaceState);
	        this.from = source["from"];
	        this.to = source["to"];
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
	export class OpenedFile {
	    path: string;
	    content: string;
	    compileTarget: string;
	    affectsBuild: boolean;
	
	    static createFrom(source: any = {}) {
	        return new OpenedFile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.content = source["content"];
	        this.compileTarget = source["compileTarget"];
	        this.affectsBuild = source["affectsBuild"];
	    }
	}
	export class RecentFolder {
	    path: string;
	    location: string;
	    gitRoot: string;
	
	    static createFrom(source: any = {}) {
	        return new RecentFolder(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.location = source["location"];
	        this.gitRoot = source["gitRoot"];
	    }
	}
	export class SaveResult {
	    saved: boolean;
	    affectsBuild: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SaveResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.saved = source["saved"];
	        this.affectsBuild = source["affectsBuild"];
	    }
	}
	export class StartScreen {
	    repositoryPath: string;
	    projects: core.ProjectInfo[];
	    quickDocs: core.ProjectInfo[];
	    staleQuickDocs: core.ProjectInfo[];
	    staleAfterHours: number;
	    recent: RecentFolder[];
	    pluginsPath: string;
	    warnings: string[];
	    templates: core.TemplateInfo[];
	
	    static createFrom(source: any = {}) {
	        return new StartScreen(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.repositoryPath = source["repositoryPath"];
	        this.projects = this.convertValues(source["projects"], core.ProjectInfo);
	        this.quickDocs = this.convertValues(source["quickDocs"], core.ProjectInfo);
	        this.staleQuickDocs = this.convertValues(source["staleQuickDocs"], core.ProjectInfo);
	        this.staleAfterHours = source["staleAfterHours"];
	        this.recent = this.convertValues(source["recent"], RecentFolder);
	        this.pluginsPath = source["pluginsPath"];
	        this.warnings = source["warnings"];
	        this.templates = this.convertValues(source["templates"], core.TemplateInfo);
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
	export class SyncTexBackwardResult {
	    found: boolean;
	    file: string;
	    line: number;
	    reason?: string;
	
	    static createFrom(source: any = {}) {
	        return new SyncTexBackwardResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.found = source["found"];
	        this.file = source["file"];
	        this.line = source["line"];
	        this.reason = source["reason"];
	    }
	}
	export class SyncTexForwardResult {
	    found: boolean;
	    page: number;
	    x: number;
	    y: number;
	    width: number;
	    height: number;
	    reason?: string;
	
	    static createFrom(source: any = {}) {
	        return new SyncTexForwardResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.found = source["found"];
	        this.page = source["page"];
	        this.x = source["x"];
	        this.y = source["y"];
	        this.width = source["width"];
	        this.height = source["height"];
	        this.reason = source["reason"];
	    }
	}
	export class TerminalResult {
	    command: string;
	    folder: string;
	    output: string;
	    exitCode: number;
	    timedOut: boolean;
	    canceled: boolean;
	    durationMs: number;
	    runId: number;
	
	    static createFrom(source: any = {}) {
	        return new TerminalResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.command = source["command"];
	        this.folder = source["folder"];
	        this.output = source["output"];
	        this.exitCode = source["exitCode"];
	        this.timedOut = source["timedOut"];
	        this.canceled = source["canceled"];
	        this.durationMs = source["durationMs"];
	        this.runId = source["runId"];
	    }
	}

}

export namespace shell {
	
	export class Palette {
	    background: string;
	    foreground: string;
	    cursor: string;
	    selection: string;
	    ansi: string[];
	
	    static createFrom(source: any = {}) {
	        return new Palette(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.background = source["background"];
	        this.foreground = source["foreground"];
	        this.cursor = source["cursor"];
	        this.selection = source["selection"];
	        this.ansi = source["ansi"];
	    }
	}
	export class Appearance {
	    source: string;
	    profile: string;
	    fontFamily: string;
	    fontSize: number;
	    lineHeight: number;
	    cursorStyle: string;
	    cursorBlink: boolean;
	    light: Palette;
	    dark: Palette;
	    warnings: string[];
	
	    static createFrom(source: any = {}) {
	        return new Appearance(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.source = source["source"];
	        this.profile = source["profile"];
	        this.fontFamily = source["fontFamily"];
	        this.fontSize = source["fontSize"];
	        this.lineHeight = source["lineHeight"];
	        this.cursorStyle = source["cursorStyle"];
	        this.cursorBlink = source["cursorBlink"];
	        this.light = this.convertValues(source["light"], Palette);
	        this.dark = this.convertValues(source["dark"], Palette);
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

export namespace system {
	
	export class RepositoryOption {
	    scope: string;
	    path: string;
	    available: boolean;
	    reason?: string;
	
	    static createFrom(source: any = {}) {
	        return new RepositoryOption(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.scope = source["scope"];
	        this.path = source["path"];
	        this.available = source["available"];
	        this.reason = source["reason"];
	    }
	}
	export class RepositoryOptions {
	    os: string;
	    osName: string;
	    user: RepositoryOption;
	    shared: RepositoryOption;
	    warnings: string[];
	    currentScope: string;
	    currentPath: string;
	
	    static createFrom(source: any = {}) {
	        return new RepositoryOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.os = source["os"];
	        this.osName = source["osName"];
	        this.user = this.convertValues(source["user"], RepositoryOption);
	        this.shared = this.convertValues(source["shared"], RepositoryOption);
	        this.warnings = source["warnings"];
	        this.currentScope = source["currentScope"];
	        this.currentPath = source["currentPath"];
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
	export class HealthStatus {
	    hasPdfLaTeX: boolean;
	    hasXeLaTeX: boolean;
	    hasLuaLaTeX: boolean;
	    hasLatexmk: boolean;
	    hasBibTeX: boolean;
	    hasBiber: boolean;
	    hasKpsewhich: boolean;
	    totalRAMGB: number;
	    cpuCores: number;
	    freeDiskSpaceGB: number;
	    hardwareTier: string;
	    hardwareTierId: string;
	    repository: RepositoryOptions;
	    warnings: string[];
	
	    static createFrom(source: any = {}) {
	        return new HealthStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hasPdfLaTeX = source["hasPdfLaTeX"];
	        this.hasXeLaTeX = source["hasXeLaTeX"];
	        this.hasLuaLaTeX = source["hasLuaLaTeX"];
	        this.hasLatexmk = source["hasLatexmk"];
	        this.hasBibTeX = source["hasBibTeX"];
	        this.hasBiber = source["hasBiber"];
	        this.hasKpsewhich = source["hasKpsewhich"];
	        this.totalRAMGB = source["totalRAMGB"];
	        this.cpuCores = source["cpuCores"];
	        this.freeDiskSpaceGB = source["freeDiskSpaceGB"];
	        this.hardwareTier = source["hardwareTier"];
	        this.hardwareTierId = source["hardwareTierId"];
	        this.repository = this.convertValues(source["repository"], RepositoryOptions);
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

