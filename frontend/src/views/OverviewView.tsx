import {ArrowUpRight, Boxes, ShieldCheck, Users} from 'lucide-react'
import {useOutletContext} from 'react-router-dom'
import type {ShellContext} from './ShellView'
import {ProductLink} from '../components/ProductLink'

export function OverviewView() {
    const {profile, modules} = useOutletContext<ShellContext>()
    const firstName = profile.firstName || profile.displayName

    return <div className="overview-page">
        <section className="overview-hero">
            <div><span className="eyebrow">Рабочее пространство</span>
                <h1>Добро пожаловать, {firstName}</h1>
                <p>Ваши модули и доступы команды в одном рабочем пространстве.</p></div>
            <div className="hero-orbit" aria-hidden="true"><span><Boxes size={22}/></span><span><Users
                size={22}/></span>
                <div className="brand-mark">A</div>
            </div>
        </section>
        <div className="section-heading">
            <div><span className="eyebrow">Модули Aura</span><h2>Продолжить работу</h2></div>
            <ProductLink className="text-link" to="/groups">Управление доступами <ArrowUpRight size={16}/></ProductLink>
        </div>
        <div className="module-grid">
            {modules.map(module => <ProductLink className="module-card blue" to={module.frontendRoute} key={module.id}>
                <div className="module-icon"><Boxes size={24}/></div>
                <span className="eyebrow">Модуль Aura</span><h3>{module.name}</h3>
                <strong>Открыть <ArrowUpRight size={17}/></strong>
            </ProductLink>)}
        </div>
        <section className="access-callout">
            <div className="callout-icon"><ShieldCheck size={24}/></div>
            <div><h3>Доступы команды</h3><p>Назначайте модули группам и управляйте доступом участников.</p></div>
            <ProductLink className="secondary button-link" to="/groups">Проверить группы</ProductLink></section>
    </div>
}
