import {cleanup, fireEvent, render, screen, waitFor} from '@testing-library/react'
import {afterEach, expect, test, vi} from 'vitest'
import {ShortlinkView} from './ShortlinkView'

vi.mock('../model/clipboard', () => ({copyText: vi.fn().mockResolvedValue(undefined)}))

afterEach(() => {
    cleanup()
    vi.unstubAllGlobals()
})

test('opens and copies short links on the public root domain', async () => {
    vi.stubGlobal('location', {hostname: 'shortlink.aura-platform.test', protocol: 'http:', port: ''})
    const {copyText} = await import('../model/clipboard')
    render(<ShortlinkView links={[{
        id: '1', code: 'OCR26H4F0n', targetURL: 'https://example.com',
        shortPath: '/s/OCR26H4F0n', createdAt: '2026-11-28T00:00:00Z',
    }]} error="" onCreate={vi.fn()} onDelete={vi.fn()}/>)

    expect(screen.getByRole('link', {name: 'http://aura-platform.test/s/OCR26H4F0n'}))
        .toHaveAttribute('href', 'http://aura-platform.test/s/OCR26H4F0n')
    fireEvent.click(screen.getByRole('button', {name: 'Копировать'}))
    await waitFor(() => expect(copyText).toHaveBeenCalledWith('http://aura-platform.test/s/OCR26H4F0n'))
})
