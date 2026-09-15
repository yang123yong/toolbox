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

