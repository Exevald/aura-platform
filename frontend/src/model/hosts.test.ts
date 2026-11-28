import {afterEach, expect, test, vi} from 'vitest'
import {moduleForPath, safeReturnURL, setCatalogue} from './hosts'

afterEach(() => {
    setCatalogue([]);
    vi.unstubAllGlobals()
})

test('maps registered routes to module hosts and rejects other return addresses', () => {
    vi.stubGlobal('location', {
        hostname: 'aura-platform.test',
        protocol: 'http:',
        port: '',
        href: 'http://aura-platform.test/'
    })
    setCatalogue([{id: '1', code: 'editor', name: 'Editor', frontendRoute: '/documents', defaultEnabled: true}])
    expect(moduleForPath('/documents/123')?.code).toBe('editor')
    expect(safeReturnURL('http://editor.aura-platform.test/documents/123').hostname).toBe('editor.aura-platform.test')
    expect(safeReturnURL('http://evil.example/documents').hostname).toBe('aura-platform.test')
    expect(safeReturnURL('http://unknown.aura-platform.test/documents').hostname).toBe('aura-platform.test')
})
