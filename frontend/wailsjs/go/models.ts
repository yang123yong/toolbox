export namespace ai {
	
	export class ChatMessage {
	    role: string;
	    content: string;
	
	    static createFrom(source: any = {}) {
	        return new ChatMessage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.role = source["role"];
	        this.content = source["content"];
	    }
	}
	export class Config {
	    enabled: boolean;
	    enableThinking: boolean;
	    enableAutonomousPet: boolean;
	    provider: string;
	    url: string;
	    apiKey: string;
	    model: string;
	    systemPrompt: string;
	    temperature: number;
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.enableThinking = source["enableThinking"];
	        this.enableAutonomousPet = source["enableAutonomousPet"];
	        this.provider = source["provider"];
	        this.url = source["url"];
	        this.apiKey = source["apiKey"];
	        this.model = source["model"];
	        this.systemPrompt = source["systemPrompt"];
	        this.temperature = source["temperature"];
	    }
	}
	export class PetBehaviorIntent {
	    action: string;
	    expression: string;
	    speech: string;
	    mood: string;
	    durationMs: number;
	
	    static createFrom(source: any = {}) {
	        return new PetBehaviorIntent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.action = source["action"];
	        this.expression = source["expression"];
	        this.speech = source["speech"];
	        this.mood = source["mood"];
	        this.durationMs = source["durationMs"];
	    }
	}
	export class PetProfile {
	    nickname: string;
	    preferences: string;
	
	    static createFrom(source: any = {}) {
	        return new PetProfile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.nickname = source["nickname"];
	        this.preferences = source["preferences"];
	    }
	}
	export class PetMemory {
	    profile: PetProfile;
	    summary: string;
	    messages: ChatMessage[];
	
	    static createFrom(source: any = {}) {
	        return new PetMemory(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.profile = this.convertValues(source["profile"], PetProfile);
	        this.summary = source["summary"];
	        this.messages = this.convertValues(source["messages"], ChatMessage);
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
	
	export class Response {
	    content: string;
	    mood: string;
	    error?: string;
	    memoryWarning?: string;
	
	    static createFrom(source: any = {}) {
	        return new Response(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.content = source["content"];
	        this.mood = source["mood"];
	        this.error = source["error"];
	        this.memoryWarning = source["memoryWarning"];
	    }
	}

}

export namespace ipc {
	
	export class ForwardPayload {
	    tool: string;
	    action: string;
	    file: string;
	
	    static createFrom(source: any = {}) {
	        return new ForwardPayload(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tool = source["tool"];
	        this.action = source["action"];
	        this.file = source["file"];
	    }
	}

}

export namespace license {
	
	export class LicenseStatus {
	    state: string;
	    canUse: boolean;
	    trialDaysLeft: number;
	    machineId: string;
	    customer: string;
	    licenseId: string;
	    expireAt: string;
	    isPermanent: boolean;
	    tier: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new LicenseStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.state = source["state"];
	        this.canUse = source["canUse"];
	        this.trialDaysLeft = source["trialDaysLeft"];
	        this.machineId = source["machineId"];
	        this.customer = source["customer"];
	        this.licenseId = source["licenseId"];
	        this.expireAt = source["expireAt"];
	        this.isPermanent = source["isPermanent"];
	        this.tier = source["tier"];
	        this.message = source["message"];
	    }
	}

}

export namespace main {
	
	export class DiagnosticsInfo {
	    logPath: string;
	    logDir: string;
	    logExists: boolean;
	    logSizeText: string;
	    logUpdatedAt: string;
	    rotatedCount: number;
	    rotatedSize: string;
	
	    static createFrom(source: any = {}) {
	        return new DiagnosticsInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.logPath = source["logPath"];
	        this.logDir = source["logDir"];
	        this.logExists = source["logExists"];
	        this.logSizeText = source["logSizeText"];
	        this.logUpdatedAt = source["logUpdatedAt"];
	        this.rotatedCount = source["rotatedCount"];
	        this.rotatedSize = source["rotatedSize"];
	    }
	}
	export class PetWindowRect {
	    x: number;
	    y: number;
	    width: number;
	    height: number;
	
	    static createFrom(source: any = {}) {
	        return new PetWindowRect(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.x = source["x"];
	        this.y = source["y"];
	        this.width = source["width"];
	        this.height = source["height"];
	    }
	}
	export class ToolHistoryPage {
	    items: userstore.HistoryItem[];
	    total: number;
	
	    static createFrom(source: any = {}) {
	        return new ToolHistoryPage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], userstore.HistoryItem);
	        this.total = source["total"];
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

export namespace pet {
	
	export class Personality {
	    id: string;
	    label: string;
	    description: string;
	
	    static createFrom(source: any = {}) {
	        return new Personality(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.label = source["label"];
	        this.description = source["description"];
	    }
	}
	export class LifeChoice {
	    id: string;
	    label: string;
	
	    static createFrom(source: any = {}) {
	        return new LifeChoice(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.label = source["label"];
	    }
	}
	export class LifeEvent {
	    id: string;
	    kind: string;
	    at: number;
	    expiresAt: number;
	    title: string;
	    text: string;
	    animation: string;
	    choices: LifeChoice[];
	
	    static createFrom(source: any = {}) {
	        return new LifeEvent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.kind = source["kind"];
	        this.at = source["at"];
	        this.expiresAt = source["expiresAt"];
	        this.title = source["title"];
	        this.text = source["text"];
	        this.animation = source["animation"];
	        this.choices = this.convertValues(source["choices"], LifeChoice);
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
	export class LifeState {
	    enabled: boolean;
	    day: string;
	    count: number;
	    lastAt: number;
	    recent: string[];
	    pending?: LifeEvent;
	
	    static createFrom(source: any = {}) {
	        return new LifeState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.day = source["day"];
	        this.count = source["count"];
	        this.lastAt = source["lastAt"];
	        this.recent = source["recent"];
	        this.pending = this.convertValues(source["pending"], LifeEvent);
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
	export class ReminderState {
	    enabled: boolean;
	    quietStart: number;
	    quietEnd: number;
	    snoozedUntil: number;
	    lastAt: number;
	    sent: Record<string, number>;
	
	    static createFrom(source: any = {}) {
	        return new ReminderState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.quietStart = source["quietStart"];
	        this.quietEnd = source["quietEnd"];
	        this.snoozedUntil = source["snoozedUntil"];
	        this.lastAt = source["lastAt"];
	        this.sent = source["sent"];
	    }
	}
	export class DiaryEntry {
	    id: string;
	    at: number;
	    title: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new DiaryEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.at = source["at"];
	        this.title = source["title"];
	        this.message = source["message"];
	    }
	}
	export class Growth {
	    counts: Record<string, number>;
	    traits: Record<string, number>;
	    daily: Record<string, number>;
	    day: string;
	    personality: string;
	    diary: DiaryEntry[];
	    milestones: Record<string, boolean>;
	
	    static createFrom(source: any = {}) {
	        return new Growth(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.counts = source["counts"];
	        this.traits = source["traits"];
	        this.daily = source["daily"];
	        this.day = source["day"];
	        this.personality = source["personality"];
	        this.diary = this.convertValues(source["diary"], DiaryEntry);
	        this.milestones = source["milestones"];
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
	export class Event {
	    at: number;
	    action: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new Event(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.at = source["at"];
	        this.action = source["action"];
	        this.message = source["message"];
	    }
	}
	export class Snapshot {
	    version: number;
	    createdAt: number;
	    updatedAt: number;
	    happiness: number;
	    affection: number;
	    energy: number;
	    satiety: number;
	    restUntil: number;
	    cooldowns: Record<string, number>;
	    affectionDay: string;
	    affectionGain: number;
	    events: Event[];
	    // Go type: Growth
	    growth?: any;
	    // Go type: ReminderState
	    reminders?: any;
	    // Go type: LifeState
	    life?: any;
	    asOf: number;
	    resting: boolean;
	    mood: string;
	    moodLabel: string;
	    relationship: string;
	    suggestion: string;
	    personality: Personality;
	
	    static createFrom(source: any = {}) {
	        return new Snapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	        this.happiness = source["happiness"];
	        this.affection = source["affection"];
	        this.energy = source["energy"];
	        this.satiety = source["satiety"];
	        this.restUntil = source["restUntil"];
	        this.cooldowns = source["cooldowns"];
	        this.affectionDay = source["affectionDay"];
	        this.affectionGain = source["affectionGain"];
	        this.events = this.convertValues(source["events"], Event);
	        this.growth = this.convertValues(source["growth"], null);
	        this.reminders = this.convertValues(source["reminders"], null);
	        this.life = this.convertValues(source["life"], null);
	        this.asOf = source["asOf"];
	        this.resting = source["resting"];
	        this.mood = source["mood"];
	        this.moodLabel = source["moodLabel"];
	        this.relationship = source["relationship"];
	        this.suggestion = source["suggestion"];
	        this.personality = this.convertValues(source["personality"], Personality);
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
	export class Interaction {
	    attributes?: Snapshot;
	    accepted: boolean;
	    message: string;
	    animation: string;
	
	    static createFrom(source: any = {}) {
	        return new Interaction(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.attributes = this.convertValues(source["attributes"], Snapshot);
	        this.accepted = source["accepted"];
	        this.message = source["message"];
	        this.animation = source["animation"];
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
	
	export class LifeClaim {
	    event?: LifeEvent;
	    attributes?: Snapshot;
	
	    static createFrom(source: any = {}) {
	        return new LifeClaim(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.event = this.convertValues(source["event"], LifeEvent);
	        this.attributes = this.convertValues(source["attributes"], Snapshot);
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
	
	export class NeedNotice {
	    id: string;
	    action: string;
	    speech: string;
	    animation: string;
	
	    static createFrom(source: any = {}) {
	        return new NeedNotice(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.action = source["action"];
	        this.speech = source["speech"];
	        this.animation = source["animation"];
	    }
	}
	
	export class ReminderPreferences {
	    enabled: boolean;
	    quietStart: number;
	    quietEnd: number;
	    snoozedUntil: number;
	
	    static createFrom(source: any = {}) {
	        return new ReminderPreferences(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.quietStart = source["quietStart"];
	        this.quietEnd = source["quietEnd"];
	        this.snoozedUntil = source["snoozedUntil"];
	    }
	}

}

export namespace tools {
	
	export class CategoryMeta {
	    key: string;
	    name: string;
	    icon: string;
	    order: number;
	    isDesktop: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CategoryMeta(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.name = source["name"];
	        this.icon = source["icon"];
	        this.order = source["order"];
	        this.isDesktop = source["isDesktop"];
	    }
	}
	export class Info {
	    id: string;
	    name: string;
	    description: string;
	    category: string;
	    tags: string[];
	    keywords: string[];
	    icon: string;
	    order: number;
	    runtime: string;
	    stage: string;
	    version: string;
	    docPath: string;
	    degraded: string;
	
	    static createFrom(source: any = {}) {
	        return new Info(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.category = source["category"];
	        this.tags = source["tags"];
	        this.keywords = source["keywords"];
	        this.icon = source["icon"];
	        this.order = source["order"];
	        this.runtime = source["runtime"];
	        this.stage = source["stage"];
	        this.version = source["version"];
	        this.docPath = source["docPath"];
	        this.degraded = source["degraded"];
	    }
	}

}

export namespace userstore {
	
	export class DBStats {
	    dbPath: string;
	    dbSizeBytes: number;
	    dbSizeText: string;
	    kvCount: number;
	    historyCount: number;
	    secureProfileCount: number;
	    journalMode: string;
	
	    static createFrom(source: any = {}) {
	        return new DBStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.dbPath = source["dbPath"];
	        this.dbSizeBytes = source["dbSizeBytes"];
	        this.dbSizeText = source["dbSizeText"];
	        this.kvCount = source["kvCount"];
	        this.historyCount = source["historyCount"];
	        this.secureProfileCount = source["secureProfileCount"];
	        this.journalMode = source["journalMode"];
	    }
	}
	export class HistoryItem {
	    id: number;
	    module: string;
	    itemId: string;
	    payload: string;
	    createdAt: number;
	
	    static createFrom(source: any = {}) {
	        return new HistoryItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.module = source["module"];
	        this.itemId = source["itemId"];
	        this.payload = source["payload"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class StorageInfo {
	    currentDir: string;
	    defaultDir: string;
	    isCustom: boolean;
	    dataSize: string;
	    fileCount: number;
	    freeSpace: string;
	
	    static createFrom(source: any = {}) {
	        return new StorageInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.currentDir = source["currentDir"];
	        this.defaultDir = source["defaultDir"];
	        this.isCustom = source["isCustom"];
	        this.dataSize = source["dataSize"];
	        this.fileCount = source["fileCount"];
	        this.freeSpace = source["freeSpace"];
	    }
	}

}

