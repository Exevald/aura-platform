import {StrictMode} from 'react'
import {createRoot} from 'react-dom/client'
import {BrowserRouter} from 'react-router-dom'
import App from './App'
import '@fontsource/manrope/400.css'
import '@fontsource/manrope/500.css'
import '@fontsource/manrope/600.css'
import '@fontsource/manrope/700.css'
import '@fontsource/jetbrains-mono/400.css'
import './styles.css'
import './access.css'
import {type CatalogueModule, setCatalogue} from './model/hosts'

const root = createRoot(document.getElementById('root')!)

function isCatalogueModule(value: unknown): value is CatalogueModule {
    return value !== null && typeof value === 'object' &&
        'id' in value && typeof value.id === 'string' &&
        'code' in value && typeof value.code === 'string' && /^[a-z][a-z0-9-]*$/.test(value.code) &&
        'name' in value && typeof value.name === 'string' &&
        'frontendRoute' in value && typeof value.frontendRoute === 'string' &&
        value.frontendRoute.startsWith('/') && !value.frontendRoute.startsWith('//') &&
        'defaultEnabled' in value && typeof value.defaultEnabled === 'boolean'
}

fetch('/api/apps/v1/apps').then(async response => {
    if (!response.ok) throw new Error('App registry unavailable')
    const catalogue: unknown = await response.json()
    if (!Array.isArray(catalogue) || !catalogue.every(isCatalogueModule)) throw new Error('Invalid app catalogue')
    setCatalogue(catalogue)
    root.render(<StrictMode><BrowserRouter><App/></BrowserRouter></StrictMode>)
}).catch(() => root.render(<p>Каталог модулей временно недоступен. Обновите страницу.</p>))
