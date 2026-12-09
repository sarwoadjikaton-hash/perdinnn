
// this file is generated — do not edit it


/// <reference types="@sveltejs/kit" />

/**
 * This module provides access to environment variables that are injected _statically_ into your bundle at build time and are limited to _private_ access.
 * 
 * |         | Runtime                                                                    | Build time                                                               |
 * | ------- | -------------------------------------------------------------------------- | ------------------------------------------------------------------------ |
 * | Private | [`$env/dynamic/private`](https://svelte.dev/docs/kit/$env-dynamic-private) | [`$env/static/private`](https://svelte.dev/docs/kit/$env-static-private) |
 * | Public  | [`$env/dynamic/public`](https://svelte.dev/docs/kit/$env-dynamic-public)   | [`$env/static/public`](https://svelte.dev/docs/kit/$env-static-public)   |
 * 
 * Static environment variables are [loaded by Vite](https://vitejs.dev/guide/env-and-mode.html#env-files) from `.env` files and `process.env` at build time and then statically injected into your bundle at build time, enabling optimisations like dead code elimination.
 * 
 * **_Private_ access:**
 * 
 * - This module cannot be imported into client-side code
 * - This module only includes variables that _do not_ begin with [`config.kit.env.publicPrefix`](https://svelte.dev/docs/kit/configuration#env) _and do_ start with [`config.kit.env.privatePrefix`](https://svelte.dev/docs/kit/configuration#env) (if configured)
 * 
 * For example, given the following build time environment:
 * 
 * ```env
 * ENVIRONMENT=production
 * PUBLIC_BASE_URL=http://site.com
 * ```
 * 
 * With the default `publicPrefix` and `privatePrefix`:
 * 
 * ```ts
 * import { ENVIRONMENT, PUBLIC_BASE_URL } from '$env/static/private';
 * 
 * console.log(ENVIRONMENT); // => "production"
 * console.log(PUBLIC_BASE_URL); // => throws error during build
 * ```
 * 
 * The above values will be the same _even if_ different values for `ENVIRONMENT` or `PUBLIC_BASE_URL` are set at runtime, as they are statically replaced in your code with their build time values.
 */
declare module '$env/static/private' {
	export const COMPOSE_PROJECT_NAME: string;
	export const DB_HOST: string;
	export const DB_PORT: string;
	export const DB_USER: string;
	export const DB_PASSWORD: string;
	export const DB_NAME: string;
	export const DB_SSLMODE: string;
	export const REDIS_PORT: string;
	export const REDIS_PASSWORD: string;
	export const JWT_SECRET: string;
	export const JWT_EXPIRY: string;
	export const APP_PORT: string;
	export const APP_ENV: string;
	export const GIN_MODE: string;
	export const VITE_API_URL: string;
	export const FRONTEND_PORT: string;
	export const ALLOW_CLEANUP: string;
	export const SEED_DB: string;
	export const FONNTE_API: string;
	export const TELEGRAM_BOT_TOKEN: string;
	export const TELEGRAM_WEBHOOK_SECRET: string;
	export const TELEGRAM_PUBLIC_BASE_URL: string;
	export const TELEGRAM_APP_PUBLIC_URL: string;
	export const TELEGRAM_AUTO_REMINDERS: string;
	export const COMMAND_MODE: string;
	export const HOME: string;
	export const LOGNAME: string;
	export const OLDPWD: string;
	export const PATH: string;
	export const PWD: string;
	export const SHELL: string;
	export const SHLVL: string;
	export const SSH_AUTH_SOCK: string;
	export const TMPDIR: string;
	export const USER: string;
	export const VSCODE_CODE_CACHE_PATH: string;
	export const VSCODE_CRASH_REPORTER_PROCESS_TYPE: string;
	export const VSCODE_CWD: string;
	export const VSCODE_ESM_ENTRYPOINT: string;
	export const VSCODE_HANDLES_UNCAUGHT_ERRORS: string;
	export const VSCODE_IPC_HOOK: string;
	export const VSCODE_NLS_CONFIG: string;
	export const VSCODE_PID: string;
	export const XPC_FLAGS: string;
	export const XPC_SERVICE_NAME: string;
	export const __CFBundleIdentifier: string;
	export const __CF_USER_TEXT_ENCODING: string;
	export const ELECTRON_RUN_AS_NODE: string;
	export const NODE_EXTRA_CA_CERTS: string;
	export const SSL_CERT_FILE: string;
	export const NODE_USE_SYSTEM_CA: string;
	export const USERPROFILE: string;
	export const AGY_ENABLE_HUB: string;
	export const ANTIGRAVITY_VSCODE_HOST: string;
	export const ANTIGRAVITY_AUTH_SUCCESS_APP: string;
	export const ANTIGRAVITY_AGENT: string;
	export const GIT_EDITOR: string;
	export const HGEDITOR: string;
	export const JJ_EDITOR: string;
	export const TERM: string;
	export const PAGER: string;
	export const GIT_PAGER: string;
	export const JJ_PAGER: string;
	export const ANTIGRAVITY_TRAJECTORY_ID: string;
	export const ANTIGRAVITY_CONVERSATION_ID: string;
	export const ANTIGRAVITY_SOURCE_METADATA: string;
	export const ANTIGRAVITY_LS_ADDRESS: string;
	export const ANTIGRAVITY_CSRF_TOKEN: string;
	export const ANTIGRAVITY_AGENTAPI_EXE: string;
	export const ANTIGRAVITY_LS_VERSION: string;
	export const ANTIGRAVITY_PROJECT_ID: string;
	export const ANTIGRAVITY_APP_DATA_DIR: string;
	export const _: string;
	export const NODE_ENV: string;
}

/**
 * This module provides access to environment variables that are injected _statically_ into your bundle at build time and are _publicly_ accessible.
 * 
 * |         | Runtime                                                                    | Build time                                                               |
 * | ------- | -------------------------------------------------------------------------- | ------------------------------------------------------------------------ |
 * | Private | [`$env/dynamic/private`](https://svelte.dev/docs/kit/$env-dynamic-private) | [`$env/static/private`](https://svelte.dev/docs/kit/$env-static-private) |
 * | Public  | [`$env/dynamic/public`](https://svelte.dev/docs/kit/$env-dynamic-public)   | [`$env/static/public`](https://svelte.dev/docs/kit/$env-static-public)   |
 * 
 * Static environment variables are [loaded by Vite](https://vitejs.dev/guide/env-and-mode.html#env-files) from `.env` files and `process.env` at build time and then statically injected into your bundle at build time, enabling optimisations like dead code elimination.
 * 
 * **_Public_ access:**
 * 
 * - This module _can_ be imported into client-side code
 * - **Only** variables that begin with [`config.kit.env.publicPrefix`](https://svelte.dev/docs/kit/configuration#env) (which defaults to `PUBLIC_`) are included
 * 
 * For example, given the following build time environment:
 * 
 * ```env
 * ENVIRONMENT=production
 * PUBLIC_BASE_URL=http://site.com
 * ```
 * 
 * With the default `publicPrefix` and `privatePrefix`:
 * 
 * ```ts
 * import { ENVIRONMENT, PUBLIC_BASE_URL } from '$env/static/public';
 * 
 * console.log(ENVIRONMENT); // => throws error during build
 * console.log(PUBLIC_BASE_URL); // => "http://site.com"
 * ```
 * 
 * The above values will be the same _even if_ different values for `ENVIRONMENT` or `PUBLIC_BASE_URL` are set at runtime, as they are statically replaced in your code with their build time values.
 */
declare module '$env/static/public' {
	export const PUBLIC_API_URL: string;
}

/**
 * This module provides access to environment variables set _dynamically_ at runtime and that are limited to _private_ access.
 * 
 * |         | Runtime                                                                    | Build time                                                               |
 * | ------- | -------------------------------------------------------------------------- | ------------------------------------------------------------------------ |
 * | Private | [`$env/dynamic/private`](https://svelte.dev/docs/kit/$env-dynamic-private) | [`$env/static/private`](https://svelte.dev/docs/kit/$env-static-private) |
 * | Public  | [`$env/dynamic/public`](https://svelte.dev/docs/kit/$env-dynamic-public)   | [`$env/static/public`](https://svelte.dev/docs/kit/$env-static-public)   |
 * 
 * Dynamic environment variables are defined by the platform you're running on. For example if you're using [`adapter-node`](https://github.com/sveltejs/kit/tree/main/packages/adapter-node) (or running [`vite preview`](https://svelte.dev/docs/kit/cli)), this is equivalent to `process.env`.
 * 
 * **_Private_ access:**
 * 
 * - This module cannot be imported into client-side code
 * - This module includes variables that _do not_ begin with [`config.kit.env.publicPrefix`](https://svelte.dev/docs/kit/configuration#env) _and do_ start with [`config.kit.env.privatePrefix`](https://svelte.dev/docs/kit/configuration#env) (if configured)
 * 
 * > [!NOTE] In `dev`, `$env/dynamic` includes environment variables from `.env`. In `prod`, this behavior will depend on your adapter.
 * 
 * > [!NOTE] To get correct types, environment variables referenced in your code should be declared (for example in an `.env` file), even if they don't have a value until the app is deployed:
 * >
 * > ```env
 * > MY_FEATURE_FLAG=
 * > ```
 * >
 * > You can override `.env` values from the command line like so:
 * >
 * > ```sh
 * > MY_FEATURE_FLAG="enabled" npm run dev
 * > ```
 * 
 * For example, given the following runtime environment:
 * 
 * ```env
 * ENVIRONMENT=production
 * PUBLIC_BASE_URL=http://site.com
 * ```
 * 
 * With the default `publicPrefix` and `privatePrefix`:
 * 
 * ```ts
 * import { env } from '$env/dynamic/private';
 * 
 * console.log(env.ENVIRONMENT); // => "production"
 * console.log(env.PUBLIC_BASE_URL); // => undefined
 * ```
 */
declare module '$env/dynamic/private' {
	export const env: {
		COMPOSE_PROJECT_NAME: string;
		DB_HOST: string;
		DB_PORT: string;
		DB_USER: string;
		DB_PASSWORD: string;
		DB_NAME: string;
		DB_SSLMODE: string;
		REDIS_PORT: string;
		REDIS_PASSWORD: string;
		JWT_SECRET: string;
		JWT_EXPIRY: string;
		APP_PORT: string;
		APP_ENV: string;
		GIN_MODE: string;
		VITE_API_URL: string;
		FRONTEND_PORT: string;
		ALLOW_CLEANUP: string;
		SEED_DB: string;
		FONNTE_API: string;
		TELEGRAM_BOT_TOKEN: string;
		TELEGRAM_WEBHOOK_SECRET: string;
		TELEGRAM_PUBLIC_BASE_URL: string;
		TELEGRAM_APP_PUBLIC_URL: string;
		TELEGRAM_AUTO_REMINDERS: string;
		COMMAND_MODE: string;
		HOME: string;
		LOGNAME: string;
		OLDPWD: string;
		PATH: string;
		PWD: string;
		SHELL: string;
		SHLVL: string;
		SSH_AUTH_SOCK: string;
		TMPDIR: string;
		USER: string;
		VSCODE_CODE_CACHE_PATH: string;
		VSCODE_CRASH_REPORTER_PROCESS_TYPE: string;
		VSCODE_CWD: string;
		VSCODE_ESM_ENTRYPOINT: string;
		VSCODE_HANDLES_UNCAUGHT_ERRORS: string;
		VSCODE_IPC_HOOK: string;
		VSCODE_NLS_CONFIG: string;
		VSCODE_PID: string;
		XPC_FLAGS: string;
		XPC_SERVICE_NAME: string;
		__CFBundleIdentifier: string;
		__CF_USER_TEXT_ENCODING: string;
		ELECTRON_RUN_AS_NODE: string;
		NODE_EXTRA_CA_CERTS: string;
		SSL_CERT_FILE: string;
		NODE_USE_SYSTEM_CA: string;
		USERPROFILE: string;
		AGY_ENABLE_HUB: string;
		ANTIGRAVITY_VSCODE_HOST: string;
		ANTIGRAVITY_AUTH_SUCCESS_APP: string;
		ANTIGRAVITY_AGENT: string;
		GIT_EDITOR: string;
		HGEDITOR: string;
		JJ_EDITOR: string;
		TERM: string;
		PAGER: string;
		GIT_PAGER: string;
		JJ_PAGER: string;
		ANTIGRAVITY_TRAJECTORY_ID: string;
		ANTIGRAVITY_CONVERSATION_ID: string;
		ANTIGRAVITY_SOURCE_METADATA: string;
		ANTIGRAVITY_LS_ADDRESS: string;
		ANTIGRAVITY_CSRF_TOKEN: string;
		ANTIGRAVITY_AGENTAPI_EXE: string;
		ANTIGRAVITY_LS_VERSION: string;
		ANTIGRAVITY_PROJECT_ID: string;
		ANTIGRAVITY_APP_DATA_DIR: string;
		_: string;
		NODE_ENV: string;
		[key: `PUBLIC_${string}`]: undefined;
		[key: `${string}`]: string | undefined;
	}
}

/**
 * This module provides access to environment variables set _dynamically_ at runtime and that are _publicly_ accessible.
 * 
 * |         | Runtime                                                                    | Build time                                                               |
 * | ------- | -------------------------------------------------------------------------- | ------------------------------------------------------------------------ |
 * | Private | [`$env/dynamic/private`](https://svelte.dev/docs/kit/$env-dynamic-private) | [`$env/static/private`](https://svelte.dev/docs/kit/$env-static-private) |
 * | Public  | [`$env/dynamic/public`](https://svelte.dev/docs/kit/$env-dynamic-public)   | [`$env/static/public`](https://svelte.dev/docs/kit/$env-static-public)   |
 * 
 * Dynamic environment variables are defined by the platform you're running on. For example if you're using [`adapter-node`](https://github.com/sveltejs/kit/tree/main/packages/adapter-node) (or running [`vite preview`](https://svelte.dev/docs/kit/cli)), this is equivalent to `process.env`.
 * 
 * **_Public_ access:**
 * 
 * - This module _can_ be imported into client-side code
 * - **Only** variables that begin with [`config.kit.env.publicPrefix`](https://svelte.dev/docs/kit/configuration#env) (which defaults to `PUBLIC_`) are included
 * 
 * > [!NOTE] In `dev`, `$env/dynamic` includes environment variables from `.env`. In `prod`, this behavior will depend on your adapter.
 * 
 * > [!NOTE] To get correct types, environment variables referenced in your code should be declared (for example in an `.env` file), even if they don't have a value until the app is deployed:
 * >
 * > ```env
 * > MY_FEATURE_FLAG=
 * > ```
 * >
 * > You can override `.env` values from the command line like so:
 * >
 * > ```sh
 * > MY_FEATURE_FLAG="enabled" npm run dev
 * > ```
 * 
 * For example, given the following runtime environment:
 * 
 * ```env
 * ENVIRONMENT=production
 * PUBLIC_BASE_URL=http://example.com
 * ```
 * 
 * With the default `publicPrefix` and `privatePrefix`:
 * 
 * ```ts
 * import { env } from '$env/dynamic/public';
 * console.log(env.ENVIRONMENT); // => undefined, not public
 * console.log(env.PUBLIC_BASE_URL); // => "http://example.com"
 * ```
 * 
 * ```
 * 
 * ```
 */
declare module '$env/dynamic/public' {
	export const env: {
		PUBLIC_API_URL: string;
		[key: `PUBLIC_${string}`]: string | undefined;
	}
}
