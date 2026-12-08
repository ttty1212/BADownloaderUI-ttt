export namespace bilibili {
	
	export class AccountInformation {
	    avatar: string;
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new AccountInformation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.avatar = source["avatar"];
	        this.name = source["name"];
	    }
	}
	export class Audio {
	    auid: string;
	
	    static createFrom(source: any = {}) {
	        return new Audio(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.auid = source["auid"];
	    }
	}
	export class Collects {
	    user_mid: number;
	    count: number;
	
	    static createFrom(source: any = {}) {
	        return new Collects(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.user_mid = source["user_mid"];
	        this.count = source["count"];
	    }
	}
	export class CompliationInformation {
	    code: number;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new CompliationInformation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.message = source["message"];
	    }
	}
	export class FavList {
	    code: number;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new FavList(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.message = source["message"];
	    }
	}
	export class StaffInfo {
	    mid: number;
	    name: string;
	    title: string;
	
	    static createFrom(source: any = {}) {
	        return new StaffInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mid = source["mid"];
	        this.name = source["name"];
	        this.title = source["title"];
	    }
	}
	export class Video {
	    bvid: string;
	
	    static createFrom(source: any = {}) {
	        return new Video(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.bvid = source["bvid"];
	    }
	}
	export class Videos {
	    cid: number;
	    part: string;
	
	    static createFrom(source: any = {}) {
	        return new Videos(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cid = source["cid"];
	        this.part = source["part"];
	    }
	}
	export class meta {
	    id: number;
	    mid: number;
	    attr: number;
	    title: string;
	    cover: string;
	    media_count: number;
	
	    static createFrom(source: any = {}) {
	        return new meta(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.mid = source["mid"];
	        this.attr = source["attr"];
	        this.title = source["title"];
	        this.cover = source["cover"];
	        this.media_count = source["media_count"];
	    }
	}

}

export namespace main {
	
	export class Account {
	    is_login: boolean;
	    use_account: boolean;
	    sessdata: string;
	    bili_jct: string;
	    dede_user_id: string;
	    dede_user_id__ck_md5: string;
	    sid: string;
	
	    static createFrom(source: any = {}) {
	        return new Account(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.is_login = source["is_login"];
	        this.use_account = source["use_account"];
	        this.sessdata = source["sessdata"];
	        this.bili_jct = source["bili_jct"];
	        this.dede_user_id = source["dede_user_id"];
	        this.dede_user_id__ck_md5 = source["dede_user_id__ck_md5"];
	        this.sid = source["sid"];
	    }
	}
	export class AudioConfig {
	    quality: string;
	
	    static createFrom(source: any = {}) {
	        return new AudioConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.quality = source["quality"];
	    }
	}
	export class AudioInformation {
	    quality: number;
	    stream: string;
	
	    static createFrom(source: any = {}) {
	        return new AudioInformation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.quality = source["quality"];
	        this.stream = source["stream"];
	    }
	}
	export class PlaylistConfig {
	    update_enabled: boolean;
	
	    static createFrom(source: any = {}) {
	        return new PlaylistConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.update_enabled = source["update_enabled"];
	    }
	}
	export class FileConfig {
	    convert_format: boolean;
	    file_name_template: string;
	    download_path: string;
	    cache_path: string;
	    videolist_path: string;
	
	    static createFrom(source: any = {}) {
	        return new FileConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.convert_format = source["convert_format"];
	        this.file_name_template = source["file_name_template"];
	        this.download_path = source["download_path"];
	        this.cache_path = source["cache_path"];
	        this.videolist_path = source["videolist_path"];
	    }
	}
	export class DownloadConfig {
	    download_threads: number;
	    retry_count: number;
	
	    static createFrom(source: any = {}) {
	        return new DownloadConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.download_threads = source["download_threads"];
	        this.retry_count = source["retry_count"];
	    }
	}
	export class Config {
	    config_version: number;
	    delete_cache: boolean;
	    theme: string;
	    download_config: DownloadConfig;
	    file_config: FileConfig;
	    audio_config: AudioConfig;
	    playlist_config: PlaylistConfig;
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.config_version = source["config_version"];
	        this.delete_cache = source["delete_cache"];
	        this.theme = source["theme"];
	        this.download_config = this.convertValues(source["download_config"], DownloadConfig);
	        this.file_config = this.convertValues(source["file_config"], FileConfig);
	        this.audio_config = this.convertValues(source["audio_config"], AudioConfig);
	        this.playlist_config = this.convertValues(source["playlist_config"], PlaylistConfig);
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
	
	export class DownloadOption {
	    song_name: boolean;
	    song_cover: boolean;
	    song_author: boolean;
	    multi_author: boolean;
	    song_desc: boolean;
	    song_tags: boolean;
	    song_bvid: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DownloadOption(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.song_name = source["song_name"];
	        this.song_cover = source["song_cover"];
	        this.song_author = source["song_author"];
	        this.multi_author = source["multi_author"];
	        this.song_desc = source["song_desc"];
	        this.song_tags = source["song_tags"];
	        this.song_bvid = source["song_bvid"];
	    }
	}
	
	export class LibraryResult {
	    path: string;
	    total: number;
	    success: number;
	    skipped: number;
	    failed: number;
	    warnings: string[];
	    errors: string[];
	
	    static createFrom(source: any = {}) {
	        return new LibraryResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.total = source["total"];
	        this.success = source["success"];
	        this.skipped = source["skipped"];
	        this.failed = source["failed"];
	        this.warnings = source["warnings"];
	        this.errors = source["errors"];
	    }
	}
	export class MetaInformation {
	    song_name: string;
	    cover: string;
	    author: string;
	    authors: string[];
	    author_mids: number[];
	    author_roles: string[];
	    up_mid: number;
	    desc: string;
	    tags: string[];
	    tags_warning?: string;
	    lyrics_path: string;
	
	    static createFrom(source: any = {}) {
	        return new MetaInformation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.song_name = source["song_name"];
	        this.cover = source["cover"];
	        this.author = source["author"];
	        this.authors = source["authors"];
	        this.author_mids = source["author_mids"];
	        this.author_roles = source["author_roles"];
	        this.up_mid = source["up_mid"];
	        this.desc = source["desc"];
	        this.tags = source["tags"];
	        this.tags_warning = source["tags_warning"];
	        this.lyrics_path = source["lyrics_path"];
	    }
	}
	
	export class PlaylistEntry {
	    order: number;
	    media_id: number;
	    media_type: string;
	    bvid?: string;
	    auid?: string;
	    cid: number;
	    part_id: number;
	    title: string;
	    page_title?: string;
	    artist?: string;
	    fav_time: number;
	    file: string;
	    in_favorite: boolean;
	    available: boolean;
	    status?: string;
	    source_update_failed?: boolean;
	    excluded?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new PlaylistEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.order = source["order"];
	        this.media_id = source["media_id"];
	        this.media_type = source["media_type"];
	        this.bvid = source["bvid"];
	        this.auid = source["auid"];
	        this.cid = source["cid"];
	        this.part_id = source["part_id"];
	        this.title = source["title"];
	        this.page_title = source["page_title"];
	        this.artist = source["artist"];
	        this.fav_time = source["fav_time"];
	        this.file = source["file"];
	        this.in_favorite = source["in_favorite"];
	        this.available = source["available"];
	        this.status = source["status"];
	        this.source_update_failed = source["source_update_failed"];
	        this.excluded = source["excluded"];
	    }
	}
	export class PlaylistDiff {
	    exists: boolean;
	    added: number;
	    removed: number;
	    source_changed: number;
	    invalid: number;
	    unknown: number;
	    added_entries: PlaylistEntry[];
	    removed_entries: PlaylistEntry[];
	    source_changed_entries: PlaylistEntry[];
	    invalid_entries: PlaylistEntry[];
	    unknown_entries: PlaylistEntry[];
	
	    static createFrom(source: any = {}) {
	        return new PlaylistDiff(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.exists = source["exists"];
	        this.added = source["added"];
	        this.removed = source["removed"];
	        this.source_changed = source["source_changed"];
	        this.invalid = source["invalid"];
	        this.unknown = source["unknown"];
	        this.added_entries = this.convertValues(source["added_entries"], PlaylistEntry);
	        this.removed_entries = this.convertValues(source["removed_entries"], PlaylistEntry);
	        this.source_changed_entries = this.convertValues(source["source_changed_entries"], PlaylistEntry);
	        this.invalid_entries = this.convertValues(source["invalid_entries"], PlaylistEntry);
	        this.unknown_entries = this.convertValues(source["unknown_entries"], PlaylistEntry);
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
	
	export class PlaylistUpdateResult {
	    diff: PlaylistDiff;
	    downloaded: number;
	    failed: number;
	    playlist_path: string;
	
	    static createFrom(source: any = {}) {
	        return new PlaylistUpdateResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.diff = this.convertValues(source["diff"], PlaylistDiff);
	        this.downloaded = source["downloaded"];
	        this.failed = source["failed"];
	        this.playlist_path = source["playlist_path"];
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
	export class RenamePreview {
	    old_name: string;
	    new_name: string;
	    reason: string;
	    target_exists: boolean;
	
	    static createFrom(source: any = {}) {
	        return new RenamePreview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.old_name = source["old_name"];
	        this.new_name = source["new_name"];
	        this.reason = source["reason"];
	        this.target_exists = source["target_exists"];
	    }
	}
	export class VideoInformation {
	    bvid: string;
	    cid: number;
	    title: string;
	    page_title: string;
	    format: string;
	    part_id: number;
	    is_audio: boolean;
	    delete: boolean;
	    fav_id?: number;
	    fav_title?: string;
	    fav_time?: number;
	    fav_order?: number;
	    media_id?: number;
	    media_type?: string;
	    status?: string;
	    tags_warning?: string;
	
	    static createFrom(source: any = {}) {
	        return new VideoInformation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.bvid = source["bvid"];
	        this.cid = source["cid"];
	        this.title = source["title"];
	        this.page_title = source["page_title"];
	        this.format = source["format"];
	        this.part_id = source["part_id"];
	        this.is_audio = source["is_audio"];
	        this.delete = source["delete"];
	        this.fav_id = source["fav_id"];
	        this.fav_title = source["fav_title"];
	        this.fav_time = source["fav_time"];
	        this.fav_order = source["fav_order"];
	        this.media_id = source["media_id"];
	        this.media_type = source["media_type"];
	        this.status = source["status"];
	        this.tags_warning = source["tags_warning"];
	    }
	}
	export class VideoList {
	    count: number;
	
	    static createFrom(source: any = {}) {
	        return new VideoList(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.count = source["count"];
	    }
	}

}

