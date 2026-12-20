export namespace model {
	
	export class ToolStep {
	    index: number;
	    lineNumber: number;
	    layerIndex: number;
	    moveType: string;
	    phase: string;
	    fromZ: number;
	    fromX: number;
	    toZ: number;
	    toX: number;
	    gcodeLine: string;
	
	    static createFrom(source: any = {}) {
	        return new ToolStep(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.index = source["index"];
	        this.lineNumber = source["lineNumber"];
	        this.layerIndex = source["layerIndex"];
	        this.moveType = source["moveType"];
	        this.phase = source["phase"];
	        this.fromZ = source["fromZ"];
	        this.fromX = source["fromX"];
	        this.toZ = source["toZ"];
	        this.toX = source["toX"];
	        this.gcodeLine = source["gcodeLine"];
	    }
	}
	export class LayerSummary {
	    layerIndex: number;
	    targetX: number;
	    retractX: number;
	    zLeftBound: number;
	    zRightBound: number;
	    zProgMin: number;
	    zProgMax: number;
	    zMid: number;
	    cutCount: number;
	    availableW: number;
	
	    static createFrom(source: any = {}) {
	        return new LayerSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.layerIndex = source["layerIndex"];
	        this.targetX = source["targetX"];
	        this.retractX = source["retractX"];
	        this.zLeftBound = source["zLeftBound"];
	        this.zRightBound = source["zRightBound"];
	        this.zProgMin = source["zProgMin"];
	        this.zProgMax = source["zProgMax"];
	        this.zMid = source["zMid"];
	        this.cutCount = source["cutCount"];
	        this.availableW = source["availableW"];
	    }
	}
	export class CornerFilletPreview {
	    radius: number;
	    centerZ: number;
	    centerR: number;
	    wallTanZ: number;
	    wallTanR: number;
	    bottomTanZ: number;
	    effectiveRadius: number;
	    allowanceWallTanZ: number;
	    allowanceWallTanR: number;
	    allowanceBotTanZ: number;

	    static createFrom(source: any = {}) {
	        return new CornerFilletPreview(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.radius = source["radius"];
	        this.centerZ = source["centerZ"];
	        this.centerR = source["centerR"];
	        this.wallTanZ = source["wallTanZ"];
	        this.wallTanR = source["wallTanR"];
	        this.bottomTanZ = source["bottomTanZ"];
	        this.effectiveRadius = source["effectiveRadius"];
	        this.allowanceWallTanZ = source["allowanceWallTanZ"];
	        this.allowanceWallTanR = source["allowanceWallTanR"];
	        this.allowanceBotTanZ = source["allowanceBotTanZ"];
	    }
	}
	export class GeometryPreview {
	    dMajor: number;
	    dMinor: number;
	    xTarget: number;
	    zPointA: number;
	    zPointB: number;
	    zPointC: number;
	    zPointD: number;
	    zRightAllowanceTop: number;
	    zLeftAllowanceTop: number;
	    zRightAllowanceBottom: number;
	    zLeftAllowanceBottom: number;
	    toolWidth: number;
	    zStart: number;
	    rightFillet: CornerFilletPreview;
	    leftFillet: CornerFilletPreview;
	
	    static createFrom(source: any = {}) {
	        return new GeometryPreview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.dMajor = source["dMajor"];
	        this.dMinor = source["dMinor"];
	        this.xTarget = source["xTarget"];
	        this.zPointA = source["zPointA"];
	        this.zPointB = source["zPointB"];
	        this.zPointC = source["zPointC"];
	        this.zPointD = source["zPointD"];
	        this.zRightAllowanceTop = source["zRightAllowanceTop"];
	        this.zLeftAllowanceTop = source["zLeftAllowanceTop"];
	        this.zRightAllowanceBottom = source["zRightAllowanceBottom"];
	        this.zLeftAllowanceBottom = source["zLeftAllowanceBottom"];
	        this.toolWidth = source["toolWidth"];
	        this.zStart = source["zStart"];
	        this.rightFillet = this.convertValues(source["rightFillet"], CornerFilletPreview);
	        this.leftFillet = this.convertValues(source["leftFillet"], CornerFilletPreview);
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
	export class ValidationIssue {
	    level: string;
	    field: string;
	    code: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new ValidationIssue(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.level = source["level"];
	        this.field = source["field"];
	        this.code = source["code"];
	        this.message = source["message"];
	    }
	}
	export class CalculateResult {
	    valid: boolean;
	    issues: ValidationIssue[];
	    geometry?: GeometryPreview;
	    layers: LayerSummary[];
	    steps: ToolStep[];
	    gcodeLines: string[];
	    gcodeText: string;
	    totalCuts: number;
	    layerCount: number;
	    truncated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CalculateResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.valid = source["valid"];
	        this.issues = this.convertValues(source["issues"], ValidationIssue);
	        this.geometry = this.convertValues(source["geometry"], GeometryPreview);
	        this.layers = this.convertValues(source["layers"], LayerSummary);
	        this.steps = this.convertValues(source["steps"], ToolStep);
	        this.gcodeLines = source["gcodeLines"];
	        this.gcodeText = source["gcodeText"];
	        this.totalCuts = source["totalCuts"];
	        this.layerCount = source["layerCount"];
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
	

	export class GrooveParams {
	    d1: string;
	    d2: string;
	    l1: string;
	    l2: string;
	    l3: string;
	    l4: string;
	    r1: string;
	    r2: string;
	    w: string;
	    layerDepth: string;
	    stepOver: string;
	    allowance: string;
	    feed: string;
	    zStart: string;
	    allowanceMode: string;
	    safeRetract: boolean;
	    programHeader: string;
	    programFooter: string;
	
	    static createFrom(source: any = {}) {
	        return new GrooveParams(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.d1 = source["d1"];
	        this.d2 = source["d2"];
	        this.l1 = source["l1"];
	        this.l2 = source["l2"];
	        this.l3 = source["l3"];
	        this.l4 = source["l4"];
	        this.r1 = source["r1"];
	        this.r2 = source["r2"];
	        this.w = source["w"];
	        this.layerDepth = source["layerDepth"];
	        this.stepOver = source["stepOver"];
	        this.allowance = source["allowance"];
	        this.feed = source["feed"];
	        this.zStart = source["zStart"];
	        this.allowanceMode = source["allowanceMode"];
	        this.safeRetract = source["safeRetract"];
	        this.programHeader = source["programHeader"];
	        this.programFooter = source["programFooter"];
	    }
	}
	
	

}

export namespace update {
	
	export class Info {
	    available: boolean;
	    currentVersion: string;
	    latestVersion: string;
	    releaseName: string;
	    releaseNotes: string;
	    releaseUrl: string;
	    downloadUrl: string;
	
	    static createFrom(source: any = {}) {
	        return new Info(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.available = source["available"];
	        this.currentVersion = source["currentVersion"];
	        this.latestVersion = source["latestVersion"];
	        this.releaseName = source["releaseName"];
	        this.releaseNotes = source["releaseNotes"];
	        this.releaseUrl = source["releaseUrl"];
	        this.downloadUrl = source["downloadUrl"];
	    }
	}

}

