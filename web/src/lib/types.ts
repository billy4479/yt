export interface VideoOption {
	id: string;
	label: string;
	height: number;
	fps?: number;
	videoFormatId: string;
	audioFormatId?: string;
	videoCodec: string;
	audioCodec?: string;
	compatible: boolean;
	recommended: boolean;
	filesizeApprox?: number;
}

export interface PlaylistEntry {
	id: string;
	title: string;
	url: string;
	duration?: number;
	thumbnail?: string;
}

export interface InfoResponse {
	type: 'video' | 'playlist';
	id: string;
	title: string;
	uploader?: string;
	duration?: number;
	thumbnail?: string;
	url: string;
	formats?: VideoOption[];
	entries?: PlaylistEntry[];
}

export type DownloadMode = 'video' | 'audio';
