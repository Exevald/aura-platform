const listeners = new Set<(url: string) => void>()

export function subscribeModuleAccessDenied(listener: (url: string) => void): () => void {
    listeners.add(listener)
    return () => listeners.delete(listener)
}

export function publishModuleAccessDenied(url: string): void {
    listeners.forEach(listener => listener(url))
}
