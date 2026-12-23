export namespace backup {
	
	export class Entry {
	    name: string;
	    path: string;
	    // Go type: time
	    when: any;
	    reason: string;
	    labels: number;
	    size: number;
	    hasSettings: boolean;
	    extra: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Entry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.when = this.convertValues(source["when"], null);
	        this.reason = source["reason"];
	        this.labels = source["labels"];
	        this.size = source["size"];
	        this.hasSettings = source["hasSettings"];
	        this.extra = source["extra"];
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

export namespace browserprint {
	
	export class Event {
	    time: string;
	    site: string;
	    what: string;
	    ok: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Event(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.time = source["time"];
	        this.site = source["site"];
	        this.what = source["what"];
	        this.ok = source["ok"];
	    }
	}

}

export namespace designer {
	
	export class Element {
	    id: string;
	    type: string;
	    x: number;
	    y: number;
	    rotation: number;
	    locked?: boolean;
	    text: string;
	    fontMM: number;
	    bold: boolean;
	    blockMM: number;
	    lines: number;
	    align: string;
	    fit?: boolean;
	    symbology: string;
	    heightMM: number;
	    module: number;
	    showText: boolean;
	    qrSize: number;
	    w: number;
	    h: number;
	    thickness: number;
	    image?: string;
	    dither: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Element(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.type = source["type"];
	        this.x = source["x"];
	        this.y = source["y"];
	        this.rotation = source["rotation"];
	        this.locked = source["locked"];
	        this.text = source["text"];
	        this.fontMM = source["fontMM"];
	        this.bold = source["bold"];
	        this.blockMM = source["blockMM"];
	        this.lines = source["lines"];
	        this.align = source["align"];
	        this.fit = source["fit"];
	        this.symbology = source["symbology"];
	        this.heightMM = source["heightMM"];
	        this.module = source["module"];
	        this.showText = source["showText"];
	        this.qrSize = source["qrSize"];
	        this.w = source["w"];
	        this.h = source["h"];
	        this.thickness = source["thickness"];
	        this.image = source["image"];
	        this.dither = source["dither"];
	    }
	}
	export class Design {
	    widthMM: number;
	    heightMM: number;
	    columns: number;
	    pitchMM: number;
	    elements: Element[];
	
	    static createFrom(source: any = {}) {
	        return new Design(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.widthMM = source["widthMM"];
	        this.heightMM = source["heightMM"];
	        this.columns = source["columns"];
	        this.pitchMM = source["pitchMM"];
	        this.elements = this.convertValues(source["elements"], Element);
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
	
	export class Info {
	    custom: string[];
	    usesSeq: boolean;
	    usesDate: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Info(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.custom = source["custom"];
	        this.usesSeq = source["usesSeq"];
	        this.usesDate = source["usesDate"];
	    }
	}
	export class Problem {
	    elementId: string;
	    message: string;
	    warning: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Problem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.elementId = source["elementId"];
	        this.message = source["message"];
	        this.warning = source["warning"];
	    }
	}
	export class Values {
	    vars: Record<string, string>;
	    seqStart: number;
	    seqDigits: number;
	    itemId: string;
	
	    static createFrom(source: any = {}) {
	        return new Values(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.vars = source["vars"];
	        this.seqStart = source["seqStart"];
	        this.seqDigits = source["seqDigits"];
	        this.itemId = source["itemId"];
	    }
	}

}

export namespace main {
	
	export class BackupStatus {
	    dir: string;
	    count: number;
	    totalBytes: number;
	    limitBytes: number;
	    // Go type: time
	    last: any;
	    pending: boolean;
	    extraDir: string;
	    // Go type: time
	    extraOK: any;
	    extraError: string;
	    trimmed: number;
	    recovered: string;
	
	    static createFrom(source: any = {}) {
	        return new BackupStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.dir = source["dir"];
	        this.count = source["count"];
	        this.totalBytes = source["totalBytes"];
	        this.limitBytes = source["limitBytes"];
	        this.last = this.convertValues(source["last"], null);
	        this.pending = source["pending"];
	        this.extraDir = source["extraDir"];
	        this.extraOK = this.convertValues(source["extraOK"], null);
	        this.extraError = source["extraError"];
	        this.trimmed = source["trimmed"];
	        this.recovered = source["recovered"];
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
	export class Box {
	    id: string;
	    x: number;
	    y: number;
	    w: number;
	    h: number;
	    img: string;
	    clipped: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Box(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.x = source["x"];
	        this.y = source["y"];
	        this.w = source["w"];
	        this.h = source["h"];
	        this.img = source["img"];
	        this.clipped = source["clipped"];
	    }
	}
	export class BridgeStatus {
	    enabled: boolean;
	    running: boolean;
	    url: string;
	    origins: string[];
	    denied: string[];
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new BridgeStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.running = source["running"];
	        this.url = source["url"];
	        this.origins = source["origins"];
	        this.denied = source["denied"];
	        this.error = source["error"];
	    }
	}
	export class BrowserPrintStatus {
	    enabled: boolean;
	    running: boolean;
	    error: string;
	    setupUrl: string;
	    log: browserprint.Event[];
	
	    static createFrom(source: any = {}) {
	        return new BrowserPrintStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.running = source["running"];
	        this.error = source["error"];
	        this.setupUrl = source["setupUrl"];
	        this.log = this.convertValues(source["log"], browserprint.Event);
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
	export class Candidate {
	    key: string;
	    name: string;
	    count: number;
	    splittable: boolean;
	    existingName: string;
	    warning: string;
	
	    static createFrom(source: any = {}) {
	        return new Candidate(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.name = source["name"];
	        this.count = source["count"];
	        this.splittable = source["splittable"];
	        this.existingName = source["existingName"];
	        this.warning = source["warning"];
	    }
	}
	export class DesignDraft {
	    design: designer.Design;
	    itemId: string;
	    name: string;
	    tags: string;
	    lastSeq: number;
	    // Go type: time
	    savedAt: any;
	    has: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DesignDraft(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.design = this.convertValues(source["design"], designer.Design);
	        this.itemId = source["itemId"];
	        this.name = source["name"];
	        this.tags = source["tags"];
	        this.lastSeq = source["lastSeq"];
	        this.savedAt = source["savedAt"];
	        this.has = source["has"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for(const kk of Object.keys(a)) {
		                a[kk] = new classs(a[kk]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DesignPreview {
	    boxes: Box[];
	    problems: designer.Problem[];
	    vars: designer.Info;
	
	    static createFrom(source: any = {}) {
	        return new DesignPreview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.boxes = this.convertValues(source["boxes"], Box);
	        this.problems = this.convertValues(source["problems"], designer.Problem);
	        this.vars = this.convertValues(source["vars"], designer.Info);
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
	export class FileView {
	    id: string;
	    name: string;
	    labels: zpl.Label[];
	    columns: number;
	    rows: number;
	    units: number;
	    unique: number;
	    hasSize: boolean;
	
	    static createFrom(source: any = {}) {
	        return new FileView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.labels = this.convertValues(source["labels"], zpl.Label);
	        this.columns = source["columns"];
	        this.rows = source["rows"];
	        this.units = source["units"];
	        this.unique = source["unique"];
	        this.hasSize = source["hasSize"];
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
	export class HistoryView {
	    id: string;
	    day: string;
	    time: string;
	    name: string;
	    labels: number;
	    copies: number;
	    printer: string;
	    speed: number;
	    darkness: number;
	    separator: string;
	
	    static createFrom(source: any = {}) {
	        return new HistoryView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.day = source["day"];
	        this.time = source["time"];
	        this.name = source["name"];
	        this.labels = source["labels"];
	        this.copies = source["copies"];
	        this.printer = source["printer"];
	        this.speed = source["speed"];
	        this.darkness = source["darkness"];
	        this.separator = source["separator"];
	    }
	}
	export class ImageLabelsRequest {
	    name: string;
	    images: string[];
	    widthMM: number;
	    heightMM: number;
	    dither: boolean;
	    rotate: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ImageLabelsRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.images = source["images"];
	        this.widthMM = source["widthMM"];
	        this.heightMM = source["heightMM"];
	        this.dither = source["dither"];
	        this.rotate = source["rotate"];
	    }
	}
	export class JobSummary {
	    rows: number;
	    separators: number;
	
	    static createFrom(source: any = {}) {
	        return new JobSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rows = source["rows"];
	        this.separators = source["separators"];
	    }
	}
	export class LibItem {
	    id: string;
	    name: string;
	    tags: string[];
	    widthMM: number;
	    heightMM: number;
	    created: string;
	    hasDesign: boolean;
	    vars: designer.Info;
	    lastSeq: number;
	    folder: string;
	
	    static createFrom(source: any = {}) {
	        return new LibItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.tags = source["tags"];
	        this.widthMM = source["widthMM"];
	        this.heightMM = source["heightMM"];
	        this.created = source["created"];
	        this.hasDesign = source["hasDesign"];
	        this.vars = this.convertValues(source["vars"], designer.Info);
	        this.lastSeq = source["lastSeq"];
	        this.folder = source["folder"];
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
	export class NewsInfo {
	    show: boolean;
	    since: string;
	    current: string;
	
	    static createFrom(source: any = {}) {
	        return new NewsInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.show = source["show"];
	        this.since = source["since"];
	        this.current = source["current"];
	    }
	}
	export class Notice {
	    ok: boolean;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new Notice(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.message = source["message"];
	    }
	}
	export class PrintPlan {
	    count: number;
	    unit: string;
	    separators: number;
	    printer: string;
	    roll: string;
	    warnings: string[];
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new PrintPlan(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.count = source["count"];
	        this.unit = source["unit"];
	        this.separators = source["separators"];
	        this.printer = source["printer"];
	        this.roll = source["roll"];
	        this.warnings = source["warnings"];
	        this.error = source["error"];
	    }
	}
	export class QueueItem {
	    id: string;
	    quantity: number;
	    vars: Record<string, string>;
	    seqStart: number;
	    seqDigits: number;
	    seqSet?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new QueueItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.quantity = source["quantity"];
	        this.vars = source["vars"];
	        this.seqStart = source["seqStart"];
	        this.seqDigits = source["seqDigits"];
	        this.seqSet = source["seqSet"];
	    }
	}
	export class QueueSummary {
	    units: number;
	    rows: number;
	    error: string;
	    plan: PrintPlan;
	
	    static createFrom(source: any = {}) {
	        return new QueueSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.units = source["units"];
	        this.rows = source["rows"];
	        this.error = source["error"];
	        this.plan = this.convertValues(source["plan"], PrintPlan);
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
	export class ReprintOptions {
	    speed: number;
	    darkness: number;
	    separator: string;
	
	    static createFrom(source: any = {}) {
	        return new ReprintOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.speed = source["speed"];
	        this.darkness = source["darkness"];
	        this.separator = source["separator"];
	    }
	}
	export class Result {
	    ok: boolean;
	    message: string;
	    id?: string;
	    partial: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Result(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.message = source["message"];
	        this.id = source["id"];
	        this.partial = source["partial"];
	    }
	}
	export class SaveDesignResult {
	    ok: boolean;
	    message: string;
	    id: string;
	
	    static createFrom(source: any = {}) {
	        return new SaveDesignResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.message = source["message"];
	        this.id = source["id"];
	    }
	}
	export class SaveRequest {
	    key: string;
	    name: string;
	    tags: string;
	
	    static createFrom(source: any = {}) {
	        return new SaveRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.name = source["name"];
	        this.tags = source["tags"];
	    }
	}
	export class SaveResult {
	    key: string;
	    ok: boolean;
	    message: string;
	    id?: string;
	
	    static createFrom(source: any = {}) {
	        return new SaveResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.ok = source["ok"];
	        this.message = source["message"];
	        this.id = source["id"];
	    }
	}
	export class Selection {
	    fileId: string;
	    indices: number[];
	
	    static createFrom(source: any = {}) {
	        return new Selection(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fileId = source["fileId"];
	        this.indices = source["indices"];
	    }
	}
	export class ServerStatus {
	    enabled: boolean;
	    running: boolean;
	    port: number;
	    hasPin: boolean;
	    error: string;
	    pin: string;
	    urls: string[];
	    qr: string;
	
	    static createFrom(source: any = {}) {
	        return new ServerStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.running = source["running"];
	        this.port = source["port"];
	        this.hasPin = source["hasPin"];
	        this.error = source["error"];
	        this.pin = source["pin"];
	        this.urls = source["urls"];
	        this.qr = source["qr"];
	    }
	}
	export class SheetInfo {
	    name: string;
	    headers: string[];
	    preview: string[][];
	    rows: number;
	    hidden: number;
	    lines: number[];
	
	    static createFrom(source: any = {}) {
	        return new SheetInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.headers = source["headers"];
	        this.preview = source["preview"];
	        this.rows = source["rows"];
	        this.hidden = source["hidden"];
	        this.lines = source["lines"];
	    }
	}
	export class SheetJob {
	    design: designer.Design;
	    mapping: Record<string, string>;
	    qtyColumn: string;
	    seqStart: number;
	    seqDigits: number;
	    action: string;
	    itemId: string;
	
	    static createFrom(source: any = {}) {
	        return new SheetJob(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.design = this.convertValues(source["design"], designer.Design);
	        this.mapping = source["mapping"];
	        this.qtyColumn = source["qtyColumn"];
	        this.seqStart = source["seqStart"];
	        this.seqDigits = source["seqDigits"];
	        this.action = source["action"];
	        this.itemId = source["itemId"];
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
	export class SheetResult {
	    ok: boolean;
	    message: string;
	    units: number;
	    rows: number;
	    nextSeq: number;
	    warnings: string[];
	
	    static createFrom(source: any = {}) {
	        return new SheetResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.message = source["message"];
	        this.units = source["units"];
	        this.rows = source["rows"];
	        this.nextSeq = source["nextSeq"];
	        this.warnings = source["warnings"];
	    }
	}
	export class UpdateInfo {
	    current: string;
	    available: boolean;
	    version: string;
	    canInstall: boolean;
	    reason: string;
	    error: string;
	    off: boolean;
	
	    static createFrom(source: any = {}) {
	        return new UpdateInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.current = source["current"];
	        this.available = source["available"];
	        this.version = source["version"];
	        this.canInstall = source["canInstall"];
	        this.reason = source["reason"];
	        this.error = source["error"];
	        this.off = source["off"];
	    }
	}
	export class WatchStatus {
	    pdfPrinter: string;
	    enabled: boolean;
	    dir: string;
	    running: boolean;
	    waiting: boolean;
	    log: watch.Event[];
	
	    static createFrom(source: any = {}) {
	        return new WatchStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pdfPrinter = source["pdfPrinter"];
	        this.enabled = source["enabled"];
	        this.dir = source["dir"];
	        this.running = source["running"];
	        this.waiting = source["waiting"];
	        this.log = this.convertValues(source["log"], watch.Event);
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

export namespace pdf {
	
	export class Layout {
	    mode: string;
	    widthMM: number;
	    heightMM: number;
	
	    static createFrom(source: any = {}) {
	        return new Layout(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.widthMM = source["widthMM"];
	        this.heightMM = source["heightMM"];
	    }
	}

}

export namespace store {
	
	export class Calib {
	    upMM: number;
	    rightMM: number;
	
	    static createFrom(source: any = {}) {
	        return new Calib(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.upMM = source["upMM"];
	        this.rightMM = source["rightMM"];
	    }
	}
	export class LabelSize {
	    id: string;
	    name: string;
	    widthMM: number;
	    heightMM: number;
	    columns: number;
	    colGapMM: number;
	    rowGapMM: number;
	
	    static createFrom(source: any = {}) {
	        return new LabelSize(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.widthMM = source["widthMM"];
	        this.heightMM = source["heightMM"];
	        this.columns = source["columns"];
	        this.colGapMM = source["colGapMM"];
	        this.rowGapMM = source["rowGapMM"];
	    }
	}
	export class NetPrinter {
	    name: string;
	    host: string;
	    port: number;
	
	    static createFrom(source: any = {}) {
	        return new NetPrinter(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.host = source["host"];
	        this.port = source["port"];
	    }
	}
	export class PrinterLang {
	    lang: string;
	    invert: boolean;
	    gapMM: number;
	
	    static createFrom(source: any = {}) {
	        return new PrinterLang(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.lang = source["lang"];
	        this.invert = source["invert"];
	        this.gapMM = source["gapMM"];
	    }
	}
	export class Settings {
	    printer: string;
	    preset: string;
	    sizes: LabelSize[];
	    calibration: Record<string, Calib>;
	    customW?: number;
	    customH?: number;
	    customCol?: number;
	    upMM?: number;
	    rightMM?: number;
	    separator: string;
	    pdf: pdf.Layout;
	    speed: number;
	    darkness: number;
	    netPrinters: NetPrinter[];
	    languages: Record<string, PrinterLang>;
	    watchEnabled: boolean;
	    watchDir: string;
	    watchPdfPrinter?: string;
	    serverEnabled: boolean;
	    serverPort: number;
	    serverPin: string;
	    language: string;
	    theme: string;
	    bridgeEnabled: boolean;
	    bridgeOrigins: string[];
	    browserPrintEnabled: boolean;
	    stationQty: number;
	    seeded?: number;
	    updatesOff?: boolean;
	    backupExtraDir?: string;
	    newsSeen?: string;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.printer = source["printer"];
	        this.preset = source["preset"];
	        this.sizes = this.convertValues(source["sizes"], LabelSize);
	        this.calibration = this.convertValues(source["calibration"], Calib, true);
	        this.customW = source["customW"];
	        this.customH = source["customH"];
	        this.customCol = source["customCol"];
	        this.upMM = source["upMM"];
	        this.rightMM = source["rightMM"];
	        this.separator = source["separator"];
	        this.pdf = this.convertValues(source["pdf"], pdf.Layout);
	        this.speed = source["speed"];
	        this.darkness = source["darkness"];
	        this.netPrinters = this.convertValues(source["netPrinters"], NetPrinter);
	        this.languages = this.convertValues(source["languages"], PrinterLang, true);
	        this.watchEnabled = source["watchEnabled"];
	        this.watchDir = source["watchDir"];
	        this.watchPdfPrinter = source["watchPdfPrinter"];
	        this.serverEnabled = source["serverEnabled"];
	        this.serverPort = source["serverPort"];
	        this.serverPin = source["serverPin"];
	        this.language = source["language"];
	        this.theme = source["theme"];
	        this.bridgeEnabled = source["bridgeEnabled"];
	        this.bridgeOrigins = source["bridgeOrigins"];
	        this.browserPrintEnabled = source["browserPrintEnabled"];
	        this.stationQty = source["stationQty"];
	        this.seeded = source["seeded"];
	        this.updatesOff = source["updatesOff"];
	        this.backupExtraDir = source["backupExtraDir"];
	        this.newsSeen = source["newsSeen"];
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

export namespace watch {
	
	export class Event {
	    time: string;
	    file: string;
	    ok: boolean;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new Event(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.time = source["time"];
	        this.file = source["file"];
	        this.ok = source["ok"];
	        this.message = source["message"];
	    }
	}

}

export namespace zpl {
	
	export class EditField {
	    index: number;
	    kind: string;
	    text: string;
	    editable: boolean;
	    note: string;
	    x: number;
	    y: number;
	    column: number;
	    twin: number;
	
	    static createFrom(source: any = {}) {
	        return new EditField(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.index = source["index"];
	        this.kind = source["kind"];
	        this.text = source["text"];
	        this.editable = source["editable"];
	        this.note = source["note"];
	        this.x = source["x"];
	        this.y = source["y"];
	        this.column = source["column"];
	        this.twin = source["twin"];
	    }
	}
	export class Label {
	    index: number;
	    group: number;
	    isSeparator: boolean;
	    sku: string;
	    title: string;
	    widthDots: number;
	    heightDots: number;
	
	    static createFrom(source: any = {}) {
	        return new Label(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.index = source["index"];
	        this.group = source["group"];
	        this.isSeparator = source["isSeparator"];
	        this.sku = source["sku"];
	        this.title = source["title"];
	        this.widthDots = source["widthDots"];
	        this.heightDots = source["heightDots"];
	    }
	}

}

