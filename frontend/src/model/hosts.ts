export type CatalogueModule = { id: string; code: string; name: string; frontendRoute: string; defaultEnabled: boolean }

function baseDomain(): string {
    return import.meta.env.VITE_BASE_DOMAIN || (location.hostname.endsWith('.test') ? 'aura-platform.test' : 'aura-platform.com')
}

let catalogue: readonly CatalogueModule[] = []

export function setCatalogue(modules: readonly CatalogueModule[]): void {
    catalogue = modules
}

export function modules(): readonly CatalogueModule[] {
    return catalogue
}

export function rootHost(): string {
    return baseDomain()
}

export function moduleHost(code: string): string {
    return `${code}.${baseDomain()}`
}

export function moduleForHost(host: string): CatalogueModule | undefined {
    return catalogue.find(module => moduleHost(module.code) === host)
}

export function moduleForPath(path: string): CatalogueModule | undefined {
    return catalogue.find(module => path === module.frontendRoute || path.startsWith(module.frontendRoute + '/'))
}

export function isAuraHost(): boolean {
    return location.hostname === baseDomain() || moduleForHost(location.hostname) !== undefined
}

export function rootURL(path = '/'): string {
    return `${location.protocol}//${baseDomain()}${location.port ? `:${location.port}` : ''}${path}`
}

export function navigationURL(path: string): string {
    const module = moduleForPath(path)
    const host = module ? moduleHost(module.code) : baseDomain()
    return `${location.protocol}//${host}${location.port ? `:${location.port}` : ''}${path}`
}

export function loginURL(returnTo: string): string {
    return rootURL(`/login?return=${encodeURIComponent(returnTo)}`)
}

export function safeReturnURL(raw: string | null): URL {
    if (!raw) return new URL(rootURL('/overview'))
    try {
        const url = new URL(raw ?? '', location.href)
        if (url.protocol === location.protocol && url.port === location.port && !url.username && !url.password &&
            (url.hostname === baseDomain() || moduleForHost(url.hostname) !== undefined) &&
            url.pathname !== '/login') return url
    } catch { /* invalid return URL */
    }
    return new URL(rootURL('/overview'))
}
