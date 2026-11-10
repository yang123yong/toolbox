export namespace ai {
	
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
	export class Response {
	    content: string;
	    mood: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new Response(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.content = source["content"];
	        this.mood = source["mood"];
	        this.error = source["error"];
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

