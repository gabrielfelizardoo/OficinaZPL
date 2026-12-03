export namespace main {
	
	export class Candidate {
	    key: string;
	    name: string;
	    count: number;
	    splittable: boolean;
	    existingName: string;
	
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
	    }
	}
	export class QueueItem {
	    id: string;
	    quantity: number;
	
	    static createFrom(source: any = {}) {
	        return new QueueItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.quantity = source["quantity"];
	    }
	}
	export class QueueSummary {
	    units: number;
	    rows: number;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new QueueSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.units = source["units"];
	        this.rows = source["rows"];
	        this.error = source["error"];
	    }
	}
	export class Result {
	    ok: boolean;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new Result(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.message = source["message"];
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
	
	    static createFrom(source: any = {}) {
	        return new SaveResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.ok = source["ok"];
	        this.message = source["message"];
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
	
	export class Settings {
	    printer: string;
	    preset: string;
	    customW: number;
	    customH: number;
	    customCol: number;
	    upMM: number;
	    rightMM: number;
	    separator: string;
	    pdf: pdf.Layout;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.printer = source["printer"];
	        this.preset = source["preset"];
	        this.customW = source["customW"];
	        this.customH = source["customH"];
	        this.customCol = source["customCol"];
	        this.upMM = source["upMM"];
	        this.rightMM = source["rightMM"];
	        this.separator = source["separator"];
	        this.pdf = this.convertValues(source["pdf"], pdf.Layout);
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

export namespace zpl {
	
	export class EditField {
	    index: number;
	    kind: string;
	    text: string;
	    editable: boolean;
	    note: string;
	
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

