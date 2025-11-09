export namespace models {
	
	export class VideoGenerationRequest {
	    prompt: string;
	    negativePrompt: string;
	    model: string;
	    aspectRatio: string;
	    resolution: string;
	    durationSec: number;
	    imagePath: string;
	    videoPath: string;
	    lastFramePath: string;
	    referenceImages: string[];
	    seed: number;
	    numberOfVideos: number;
	    personGeneration: string;
	
	    static createFrom(source: any = {}) {
	        return new VideoGenerationRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.prompt = source["prompt"];
	        this.negativePrompt = source["negativePrompt"];
	        this.model = source["model"];
	        this.aspectRatio = source["aspectRatio"];
	        this.resolution = source["resolution"];
	        this.durationSec = source["durationSec"];
	        this.imagePath = source["imagePath"];
	        this.videoPath = source["videoPath"];
	        this.lastFramePath = source["lastFramePath"];
	        this.referenceImages = source["referenceImages"];
	        this.seed = source["seed"];
	        this.numberOfVideos = source["numberOfVideos"];
	        this.personGeneration = source["personGeneration"];
	    }
	}
	export class VideoGenerationResponse {
	    success: boolean;
	    videoPath: string;
	    operationName: string;
	    message: string;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new VideoGenerationResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.videoPath = source["videoPath"];
	        this.operationName = source["operationName"];
	        this.message = source["message"];
	        this.error = source["error"];
	    }
	}

}

