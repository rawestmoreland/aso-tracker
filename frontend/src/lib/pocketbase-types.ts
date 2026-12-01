/**
* This file was @generated using pocketbase-typegen
*/

import type PocketBase from 'pocketbase'
import type { RecordService } from 'pocketbase'

export const Collections = {
	Authorigins: "_authOrigins",
	Externalauths: "_externalAuths",
	Mfas: "_mfas",
	Otps: "_otps",
	Superusers: "_superusers",
	Keywords: "keywords",
	LatestRanks: "latest_ranks",
	PublicReports: "public_reports",
	RankHistory: "rank_history",
	Reports: "reports",
	TrackedApps: "tracked_apps",
	Users: "users",
} as const
export type Collections = typeof Collections[keyof typeof Collections]

// Alias types for improved usability
export type IsoDateString = string
export type IsoAutoDateString = string & { readonly autodate: unique symbol }
export type RecordIdString = string
export type FileNameString = string & { readonly filename: unique symbol }
export type HTMLString = string

type ExpandType<T> = unknown extends T
	? T extends unknown
		? { expand?: unknown }
		: { expand: T }
	: { expand: T }

// System fields
export type BaseSystemFields<T = unknown> = {
	id: RecordIdString
	collectionId: string
	collectionName: Collections
} & ExpandType<T>

export type AuthSystemFields<T = unknown> = {
	email: string
	emailVisibility: boolean
	username: string
	verified: boolean
} & BaseSystemFields<T>

// Record types for each collection

export type AuthoriginsRecord = {
	collectionRef: string
	created: IsoAutoDateString
	fingerprint: string
	id: string
	recordRef: string
	updated: IsoAutoDateString
}

export type ExternalauthsRecord = {
	collectionRef: string
	created: IsoAutoDateString
	id: string
	provider: string
	providerId: string
	recordRef: string
	updated: IsoAutoDateString
}

export type MfasRecord = {
	collectionRef: string
	created: IsoAutoDateString
	id: string
	method: string
	recordRef: string
	updated: IsoAutoDateString
}

export type OtpsRecord = {
	collectionRef: string
	created: IsoAutoDateString
	id: string
	password: string
	recordRef: string
	sentTo?: string
	updated: IsoAutoDateString
}

export type SuperusersRecord = {
	created: IsoAutoDateString
	email: string
	emailVisibility?: boolean
	id: string
	password: string
	tokenKey: string
	updated: IsoAutoDateString
	verified?: boolean
}

export type KeywordsRecord = {
	country: string
	created: IsoAutoDateString
	id: string
	term: string
	tracked?: boolean
	updated: IsoAutoDateString
}

export type LatestRanksRecord<Tapp = unknown, Tchecked_at = unknown, Tkeyword = unknown, Trank = unknown, Trank_7d = unknown, Trank_first = unknown> = {
	app?: null | Tapp
	app_name?: string
	checked_at?: null | Tchecked_at
	country: string
	id: string
	is_mine?: boolean
	keyword?: null | Tkeyword
	rank?: null | Trank
	rank_7d?: null | Trank_7d
	rank_first?: null | Trank_first
	term: string
}

// Read-only view over `reports` (see backend/migrations/1794800000_report_views.go).
// Only matches when the request carries the record's slug: ?slug=...
export type PublicReportsRecord<Tview = unknown> = {
	created: IsoAutoDateString
	id: string
	slug: string
	subject: string
	view: null | Tview
	/** Markdown copy for pasting into an LLM; empty on reports without a view. */
	markdown?: string
}

export type RankHistoryRecord = {
	app: RecordIdString
	checked_at: IsoAutoDateString
	created: IsoAutoDateString
	id: string
	keyword: RecordIdString
	rank?: number
	updated: IsoAutoDateString
}

// Readable only by one allow-listed `users` account (see the reports
// migrations in backend/migrations/). Hand
// extended; `html`, `content` and `view` are omitted because the list page never
// reads them.
export type ReportsRecord = {
	created: IsoAutoDateString
	headline?: string
	id: string
	model?: string
	recipients?: string
	sent_at?: IsoDateString
	slug: string
	subject: string
	usage?: null | {
		turns?: number
		input_tokens?: number
		output_tokens?: number
		cache_read_tokens?: number
		cache_write_tokens?: number
	}
}

export type TrackedAppsRecord = {
	bundle_id?: string
	created: IsoAutoDateString
	id: string
	is_mine?: boolean
	name?: string
	seller?: string
	track_id: string
	updated: IsoAutoDateString
}

export type UsersRecord = {
	avatar?: FileNameString
	created: IsoAutoDateString
	email: string
	emailVisibility?: boolean
	id: string
	name?: string
	password: string
	tokenKey: string
	updated: IsoAutoDateString
	verified?: boolean
}

// Response types include system fields and match responses from the PocketBase API
export type AuthoriginsResponse<Texpand = unknown> = Required<AuthoriginsRecord> & BaseSystemFields<Texpand>
export type ExternalauthsResponse<Texpand = unknown> = Required<ExternalauthsRecord> & BaseSystemFields<Texpand>
export type MfasResponse<Texpand = unknown> = Required<MfasRecord> & BaseSystemFields<Texpand>
export type OtpsResponse<Texpand = unknown> = Required<OtpsRecord> & BaseSystemFields<Texpand>
export type SuperusersResponse<Texpand = unknown> = Required<SuperusersRecord> & AuthSystemFields<Texpand>
export type KeywordsResponse<Texpand = unknown> = Required<KeywordsRecord> & BaseSystemFields<Texpand>
export type LatestRanksResponse<Tapp = unknown, Tchecked_at = unknown, Tkeyword = unknown, Trank = unknown, Trank_7d = unknown, Trank_first = unknown, Texpand = unknown> = Required<LatestRanksRecord<Tapp, Tchecked_at, Tkeyword, Trank, Trank_7d, Trank_first>> & BaseSystemFields<Texpand>
export type PublicReportsResponse<Tview = unknown, Texpand = unknown> = Required<PublicReportsRecord<Tview>> & BaseSystemFields<Texpand>
export type RankHistoryResponse<Texpand = unknown> = Required<RankHistoryRecord> & BaseSystemFields<Texpand>
export type ReportsResponse<Texpand = unknown> = Required<ReportsRecord> & BaseSystemFields<Texpand>
export type TrackedAppsResponse<Texpand = unknown> = Required<TrackedAppsRecord> & BaseSystemFields<Texpand>
export type UsersResponse<Texpand = unknown> = Required<UsersRecord> & AuthSystemFields<Texpand>

// Types containing all Records and Responses, useful for creating typing helper functions

export type CollectionRecords = {
	_authOrigins: AuthoriginsRecord
	_externalAuths: ExternalauthsRecord
	_mfas: MfasRecord
	_otps: OtpsRecord
	_superusers: SuperusersRecord
	keywords: KeywordsRecord
	latest_ranks: LatestRanksRecord
	public_reports: PublicReportsRecord
	rank_history: RankHistoryRecord
	reports: ReportsRecord
	tracked_apps: TrackedAppsRecord
	users: UsersRecord
}

export type CollectionResponses = {
	_authOrigins: AuthoriginsResponse
	_externalAuths: ExternalauthsResponse
	_mfas: MfasResponse
	_otps: OtpsResponse
	_superusers: SuperusersResponse
	keywords: KeywordsResponse
	latest_ranks: LatestRanksResponse
	public_reports: PublicReportsResponse
	rank_history: RankHistoryResponse
	reports: ReportsResponse
	tracked_apps: TrackedAppsResponse
	users: UsersResponse
}

// Utility types for create/update operations

type ProcessCreateAndUpdateFields<T> = Omit<{
	// Omit AutoDate fields
	[K in keyof T as Extract<T[K], IsoAutoDateString> extends never ? K : never]: 
		// Convert FileNameString to File
		T[K] extends infer U ? 
			U extends (FileNameString | FileNameString[]) ? 
				U extends any[] ? File[] : File 
			: U
		: never
}, 'id'>

// Create type for Auth collections
export type CreateAuth<T> = {
	id?: RecordIdString
	email: string
	emailVisibility?: boolean
	password: string
	passwordConfirm: string
	verified?: boolean
} & ProcessCreateAndUpdateFields<T>

// Create type for Base collections
export type CreateBase<T> = {
	id?: RecordIdString
} & ProcessCreateAndUpdateFields<T>

// Update type for Auth collections
export type UpdateAuth<T> = Partial<
	Omit<ProcessCreateAndUpdateFields<T>, keyof AuthSystemFields>
> & {
	email?: string
	emailVisibility?: boolean
	oldPassword?: string
	password?: string
	passwordConfirm?: string
	verified?: boolean
}

// Update type for Base collections
export type UpdateBase<T> = Partial<
	Omit<ProcessCreateAndUpdateFields<T>, keyof BaseSystemFields>
>

// Get the correct create type for any collection
export type Create<T extends keyof CollectionResponses> =
	CollectionResponses[T] extends AuthSystemFields
		? CreateAuth<CollectionRecords[T]>
		: CreateBase<CollectionRecords[T]>

// Get the correct update type for any collection
export type Update<T extends keyof CollectionResponses> =
	CollectionResponses[T] extends AuthSystemFields
		? UpdateAuth<CollectionRecords[T]>
		: UpdateBase<CollectionRecords[T]>

// Type for usage with type asserted PocketBase instance
// https://github.com/pocketbase/js-sdk#specify-typescript-definitions

export type TypedPocketBase = {
	collection<T extends keyof CollectionResponses>(
		idOrName: T
	): RecordService<CollectionResponses[T]>
} & PocketBase
