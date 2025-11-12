export namespace main {
	
	export class Activation {
	    ActiveByDefault: boolean;
	    Jdk: string;
	
	    static createFrom(source: any = {}) {
	        return new Activation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ActiveByDefault = source["ActiveByDefault"];
	        this.Jdk = source["Jdk"];
	    }
	}
	export class Config {
	    name: string;
	    path: string;
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	    }
	}
	export class Repository {
	    Id: string;
	    Name: string;
	    Url: string;
	
	    static createFrom(source: any = {}) {
	        return new Repository(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Id = source["Id"];
	        this.Name = source["Name"];
	        this.Url = source["Url"];
	    }
	}
	export class Profile {
	    Id: string;
	    Activation: Activation;
	    Properties: Record<string, string>;
	    Repositories: Repository[];
	
	    static createFrom(source: any = {}) {
	        return new Profile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Id = source["Id"];
	        this.Activation = this.convertValues(source["Activation"], Activation);
	        this.Properties = source["Properties"];
	        this.Repositories = this.convertValues(source["Repositories"], Repository);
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
	export class Server {
	    Id: string;
	    Username: string;
	    Password: string;
	
	    static createFrom(source: any = {}) {
	        return new Server(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Id = source["Id"];
	        this.Username = source["Username"];
	        this.Password = source["Password"];
	    }
	}
	export class Mirror {
	    Id: string;
	    Name: string;
	    Url: string;
	    MirrorOf: string;
	
	    static createFrom(source: any = {}) {
	        return new Mirror(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Id = source["Id"];
	        this.Name = source["Name"];
	        this.Url = source["Url"];
	        this.MirrorOf = source["MirrorOf"];
	    }
	}
	export class MavenSettings {
	    XMLName: xml.Name;
	    LocalRepo: string;
	    Mirrors: Mirror[];
	    Servers: Server[];
	    Profiles: Profile[];
	    ActiveProfiles: string[];
	
	    static createFrom(source: any = {}) {
	        return new MavenSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.XMLName = this.convertValues(source["XMLName"], xml.Name);
	        this.LocalRepo = source["LocalRepo"];
	        this.Mirrors = this.convertValues(source["Mirrors"], Mirror);
	        this.Servers = this.convertValues(source["Servers"], Server);
	        this.Profiles = this.convertValues(source["Profiles"], Profile);
	        this.ActiveProfiles = source["ActiveProfiles"];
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

export namespace xml {
	
	export class Name {
	    Space: string;
	    Local: string;
	
	    static createFrom(source: any = {}) {
	        return new Name(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Space = source["Space"];
	        this.Local = source["Local"];
	    }
	}

}

