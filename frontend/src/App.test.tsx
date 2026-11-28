import {cleanup, fireEvent, render, screen, waitFor} from '@testing-library/react'
import {MemoryRouter} from 'react-router-dom'
import App from './App'
import {afterEach, beforeEach, expect, test, vi} from 'vitest'
import {setCatalogue} from './model/hosts'

const profile = {
    userID: '7c8e21f3-93f4-43f5-9b42-6171247d495c',
    displayName: 'Ada',
    firstName: 'Ada',
    lastName: 'Lovelace',
    email: 'ada@example.com'
}
const workspace = {id: profile.userID, kind: 'personal', name: 'Ada', role: 'owner', members: []}

function jsonResponse(body: unknown, status = 200) {
    return new Response(JSON.stringify(body), {status, headers: {'Content-Type': 'application/json'}})
}

beforeEach(() => {
    setCatalogue([{
        id: '1',
        code: 'editor',
        name: 'Редактор документов',
        frontendRoute: '/documents',
        defaultEnabled: true
    }])
    vi.stubGlobal('location', {
        hostname: 'aura-platform.test',
        origin: 'http://aura-platform.test',
        protocol: 'http:',
        port: '',
        href: 'http://aura-platform.test/login',
        search: '',
        pathname: '/login',
        replace: vi.fn(),
        assign: vi.fn()
    })
    const values = new Map<string, string>()
    vi.stubGlobal('localStorage', {
        getItem: (key: string) => values.get(key) ?? null,
        setItem: (key: string, value: string) => {
            values.set(key, value)
        },
        removeItem: (key: string) => {
            values.delete(key)
        },
    })
})

afterEach(() => {
    cleanup()
    vi.unstubAllGlobals()
    setCatalogue([])
})

test('renders login screen when there is no active session', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse({message: 'authentication required'}, 401)))
    render(<MemoryRouter initialEntries={['/login']}><App/></MemoryRouter>)
    expect(await screen.findByRole('heading', {name: 'Войти'})).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', {name: 'Нет аккаунта? Зарегистрироваться'}))
    expect(screen.getByLabelText('Пароль')).toHaveAttribute('minlength', '8')
})

test('redirects only once when a product session expires', async () => {
    const assign = vi.fn()
    vi.stubGlobal('location', {
        hostname: 'editor.aura-platform.test',
        origin: 'http://editor.aura-platform.test',
        protocol: 'http:',
        port: '',
        href: 'http://editor.aura-platform.test/documents',
        pathname: '/documents',
        assign,
    })
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse({message: 'authentication required'}, 401)))

    render(<MemoryRouter initialEntries={['/documents']}><App/></MemoryRouter>)

    await waitFor(() => expect(assign).toHaveBeenCalledTimes(1))
    expect(assign.mock.calls[0][0]).toContain('http://aura-platform.test/login?return=')
})

test('restores an existing session instead of showing login', async () => {
    vi.stubGlobal('fetch', vi.fn((input: RequestInfo | URL) => {
        const url = String(input)
        if (url === '/api/bff/v1/me') return Promise.resolve(jsonResponse(profile))
        if (url === '/api/workspaces/v1/workspaces') return Promise.resolve(jsonResponse([workspace]))
        if (['/api/usergroups/v1/groups', '/api/access/v1/modules', '/api/access/v1/group-module-accesses'].includes(url)) return Promise.resolve(jsonResponse([]))
        return Promise.resolve(jsonResponse({message: 'not found'}, 404))
    }))
    render(<MemoryRouter initialEntries={['/login']}><App/></MemoryRouter>)
    expect(await screen.findByRole('heading', {name: 'Добро пожаловать, Ada'})).toBeInTheDocument()
})

test('detects a cross-subdomain login when the login tab receives focus', async () => {
    let authenticated = false
    vi.stubGlobal('fetch', vi.fn((input: RequestInfo | URL) => {
        const url = String(input)
        if (url === '/api/bff/v1/me') {
            return Promise.resolve(authenticated ? jsonResponse(profile) : jsonResponse({message: 'authentication required'}, 401))
        }
        if (url === '/api/workspaces/v1/workspaces') return Promise.resolve(jsonResponse([workspace]))
        if (['/api/usergroups/v1/groups', '/api/access/v1/modules', '/api/access/v1/group-module-accesses'].includes(url)) return Promise.resolve(jsonResponse([]))
        return Promise.resolve(jsonResponse({message: 'not found'}, 404))
    }))
    render(<MemoryRouter initialEntries={['/login']}><App/></MemoryRouter>)
    await screen.findByRole('heading', {name: 'Войти'})

    authenticated = true
    window.dispatchEvent(new Event('focus'))

    expect(await screen.findByRole('heading', {name: 'Добро пожаловать, Ada'})).toBeInTheDocument()
})

test('revalidates the session when the product tab receives focus', async () => {
    const fetchMock = vi.fn((input: RequestInfo | URL) => {
        const url = String(input)
        if (url === '/api/bff/v1/me') return Promise.resolve(jsonResponse(profile))
        if (url === '/api/workspaces/v1/workspaces') return Promise.resolve(jsonResponse([workspace]))
        if (url === '/api/editor/v1/documents') return Promise.resolve(jsonResponse([]))
        return Promise.resolve(jsonResponse({message: 'not found'}, 404))
    })
    vi.stubGlobal('fetch', fetchMock)
    render(<MemoryRouter initialEntries={['/documents']}><App/></MemoryRouter>)
    await screen.findByRole('heading', {name: 'Документы'})
    const beforeFocus = fetchMock.mock.calls.filter(([url]) => String(url) === '/api/bff/v1/me').length

    window.dispatchEvent(new Event('focus'))

    await waitFor(() => expect(fetchMock.mock.calls.filter(([url]) => String(url) === '/api/bff/v1/me')).toHaveLength(beforeFocus + 1))
})

test('replaces another account workspace before requesting documents', async () => {
    window.localStorage.setItem('aura-workspace-id', '11111111-1111-4111-8111-111111111111')
    let releaseWorkspaces!: (response: Response) => void
    const workspacesResponse = new Promise<Response>(resolve => {
        releaseWorkspaces = resolve
    })
    const fetchMock = vi.fn((input: RequestInfo | URL, init?: RequestInit) => {
        const url = String(input)
        if (url === '/api/bff/v1/me') return Promise.resolve(jsonResponse(profile))
        if (url === '/api/workspaces/v1/workspaces') return workspacesResponse
        if (url === '/api/editor/v1/documents') {
            const headers = init?.headers as Record<string, string>
            return Promise.resolve(headers['X-Workspace-ID'] === workspace.id
                ? jsonResponse([])
                : jsonResponse({message: 'workspace access denied'}, 403))
        }
        return Promise.resolve(jsonResponse({message: 'not found'}, 404))
    })
    vi.stubGlobal('fetch', fetchMock)

    render(<MemoryRouter initialEntries={['/documents']}><App/></MemoryRouter>)
    await waitFor(() => expect(fetchMock).toHaveBeenCalledWith('/api/workspaces/v1/workspaces', expect.anything()))
    expect(fetchMock.mock.calls.some(([url]) => String(url) === '/api/editor/v1/documents')).toBe(false)

    releaseWorkspaces(jsonResponse([workspace]))
    expect(await screen.findByRole('heading', {name: 'Документы'})).toBeInTheDocument()
    await waitFor(() => expect(fetchMock.mock.calls.some(([url]) => String(url) === '/api/editor/v1/documents')).toBe(true))
    expect(window.localStorage.getItem('aura-workspace-id')).toBe(workspace.id)
    expect(screen.queryByText('workspace access denied')).not.toBeInTheDocument()
})

test('clears the selected workspace on logout', async () => {
    vi.stubGlobal('fetch', vi.fn((input: RequestInfo | URL) => {
        const url = String(input)
        if (url === '/api/bff/v1/me') return Promise.resolve(jsonResponse(profile))
        if (url === '/api/workspaces/v1/workspaces') return Promise.resolve(jsonResponse([workspace]))
        if (url === '/api/public/v1/auth/logout') return Promise.resolve(new Response(null, {status: 204}))
        return Promise.resolve(jsonResponse({message: 'not found'}, 404))
    }))

    render(<MemoryRouter initialEntries={['/overview']}><App/></MemoryRouter>)
    await screen.findByRole('heading', {name: 'Добро пожаловать, Ada'})
    expect(window.localStorage.getItem('aura-workspace-id')).toBe(workspace.id)

    fireEvent.click(screen.getByRole('button', {name: 'Выйти'}))
    await waitFor(() => expect(window.localStorage.getItem('aura-workspace-id')).toBeNull())
})

test.each([
    ['/documents', '/api/editor/v1/documents'],
    ['/documents/11111111-1111-4111-8111-111111111111', '/api/editor/v1/documents/11111111-1111-4111-8111-111111111111'],
    ['/documents/new', '/api/editor/v1/documents'],
    ['/shortlinks', '/api/shortlink/v1/links'],
    ['/publications', '/api/publication/v1/releases'],
    ['/calendar', '/api/calendar/v1/calendars'],
    ['/planner', '/api/planner/v1/projects'],
])('shows the shared access screen at %s', async (path, deniedURL) => {
    vi.stubGlobal('fetch', vi.fn((input: RequestInfo | URL) => {
        const url = String(input)
        if (url === '/api/bff/v1/me') return Promise.resolve(jsonResponse(profile))
        if (url === '/api/workspaces/v1/workspaces') return Promise.resolve(jsonResponse([workspace]))
        if (url === deniedURL) return Promise.resolve(jsonResponse({message: 'module access denied'}, 403))
        return Promise.resolve(jsonResponse([]))
    }))

    render(<MemoryRouter initialEntries={[path]}><App/></MemoryRouter>)

    expect(await screen.findByRole('heading', {name: 'Нет доступа к модулю'})).toBeInTheDocument()
    expect(screen.getByText('Попросите владельца группы включить модуль в настройках доступов.')).toBeInTheDocument()
    expect(screen.getByRole('button', {name: 'На обзор'})).toBeInTheDocument()
})

test('does not replace a module page for another API denial or another 403', async () => {
    vi.stubGlobal('fetch', vi.fn((input: RequestInfo | URL) => {
        const url = String(input)
        if (url === '/api/bff/v1/me') return Promise.resolve(jsonResponse(profile))
        if (url === '/api/workspaces/v1/workspaces') return Promise.resolve(jsonResponse([workspace]))
        if (url === '/api/editor/v1/documents') return Promise.resolve(jsonResponse({message: 'module access denied'}, 403))
        if (url === '/api/publication/v1/releases') return Promise.resolve(jsonResponse([]))
        return Promise.resolve(jsonResponse({message: 'not found'}, 404))
    }))
    render(<MemoryRouter initialEntries={['/publications']}><App/></MemoryRouter>)

    expect(await screen.findByRole('heading', {name: 'Публикации'})).toBeInTheDocument()
    expect(await screen.findByText('У вас пока нет доступа к этому модулю. Попросите владельца группы включить его в настройках доступов.')).toBeInTheDocument()
    expect(screen.queryByRole('heading', {name: 'Нет доступа к модулю'})).not.toBeInTheDocument()
})

test('shows the shared screen when access is revoked after the module loads', async () => {
    vi.stubGlobal('fetch', vi.fn((input: RequestInfo | URL, init?: RequestInit) => {
        const url = String(input)
        if (url === '/api/bff/v1/me') return Promise.resolve(jsonResponse(profile))
        if (url === '/api/workspaces/v1/workspaces') return Promise.resolve(jsonResponse([workspace]))
        if (url === '/api/editor/v1/documents' && init?.method === 'POST') {
            return Promise.resolve(jsonResponse({message: 'module access denied'}, 403))
        }
        if (url === '/api/editor/v1/documents') return Promise.resolve(jsonResponse([]))
        return Promise.resolve(jsonResponse({message: 'not found'}, 404))
    }))
    render(<MemoryRouter initialEntries={['/documents']}><App/></MemoryRouter>)

    await screen.findByRole('heading', {name: 'Документы'})
    fireEvent.click(screen.getByRole('button', {name: 'Создать документ'}))

    expect(await screen.findByRole('heading', {name: 'Нет доступа к модулю'})).toBeInTheDocument()
})

test('shows a regular error for a workspace 403 and clears module denial after navigation', async () => {
    vi.stubGlobal('location', {
        hostname: 'localhost',
        origin: 'http://localhost',
        protocol: 'http:',
        port: '',
        href: 'http://localhost/documents',
        pathname: '/documents',
        assign: vi.fn()
    })
    setCatalogue([
        {id: '1', code: 'editor', name: 'Редактор документов', frontendRoute: '/documents', defaultEnabled: true},
        {id: '2', code: 'shortlink', name: 'Короткие ссылки', frontendRoute: '/shortlinks', defaultEnabled: true},
    ])
    let editorError = {message: 'workspace access denied'}
    vi.stubGlobal('fetch', vi.fn((input: RequestInfo | URL) => {
        const url = String(input)
        if (url === '/api/bff/v1/me') return Promise.resolve(jsonResponse(profile))
        if (url === '/api/workspaces/v1/workspaces') return Promise.resolve(jsonResponse([workspace]))
        if (url === '/api/editor/v1/documents') return Promise.resolve(jsonResponse(editorError, 403))
        if (url === '/api/shortlink/v1/links') return Promise.resolve(jsonResponse([]))
        return Promise.resolve(jsonResponse({message: 'not found'}, 404))
    }))
    render(<MemoryRouter initialEntries={['/documents']}><App/></MemoryRouter>)

    expect(await screen.findByRole('heading', {name: 'workspace access denied'})).toBeInTheDocument()
    expect(screen.queryByRole('heading', {name: 'Нет доступа к модулю'})).not.toBeInTheDocument()

    editorError = {message: 'module access denied'}
    fireEvent.click(screen.getByRole('link', {name: 'Короткие ссылки'}))
    expect(await screen.findByRole('heading', {name: 'Короткие ссылки'})).toBeInTheDocument()
    fireEvent.click(screen.getByRole('link', {name: 'Редактор документов'}))
    expect(await screen.findByRole('heading', {name: 'Нет доступа к модулю'})).toBeInTheDocument()
    fireEvent.click(screen.getByRole('link', {name: 'Короткие ссылки'}))
    expect(await screen.findByRole('heading', {name: 'Короткие ссылки'})).toBeInTheDocument()
    expect(screen.queryByRole('heading', {name: 'Нет доступа к модулю'})).not.toBeInTheDocument()
})
