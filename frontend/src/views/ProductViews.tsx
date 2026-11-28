import {type FormEvent, useState} from 'react'
import {Bell, CalendarDays, CheckCircle2, Plus, Trash2} from 'lucide-react'
import type {Calendar, CalendarEvent, Notification, Profile, Project, Task} from '../model/api'

const Header = ({title, detail}: { title: string; detail: string }) => <div className="page-title">
    <div><span className="eyebrow">Aura workspace</span><h1>{title}</h1><p>{detail}</p></div>
</div>

export function CalendarView(p: {
    profile: Profile;
    calendars: Calendar[];
    selected: string;
    events: CalendarEvent[];
    error: string;
    onSelect: (id: string) => void;
    onCreateCalendar: (name: string) => Promise<void>;
    onDeleteCalendar: (id: string) => Promise<void>;
    onCreateEvent: (v: Pick<CalendarEvent, 'title' | 'description' | 'startsAt' | 'endsAt' | 'timezone' | 'attendees' | 'reminders'> & {
        rrule?: string
    }) => Promise<void>;
    onDeleteEvent: (id: string) => Promise<void>
}) {
    const [name, setName] = useState(''), [title, setTitle] = useState(''), [starts, setStarts] = useState(''), [ends, setEnds] = useState(''), [rrule, setRrule] = useState('')
    const [recipientEmail, setRecipientEmail] = useState(p.profile.email), [reminderMinutes, setReminderMinutes] = useState(0), [emailReminder, setEmailReminder] = useState(true), [inAppReminder, setInAppReminder] = useState(true)
    const createCalendar = async (e: FormEvent) => {
        e.preventDefault();
        if (name.trim()) {
            await p.onCreateCalendar(name.trim());
            setName('')
        }
    }
    const createEvent = async (e: FormEvent) => {
        e.preventDefault();
        if (!title || !starts || !ends) return;
        const ownEmail = recipientEmail.trim().toLowerCase() === p.profile.email.toLowerCase();
        const sendReminder = Boolean(recipientEmail.trim() && (emailReminder || (inAppReminder && ownEmail)));
        await p.onCreateEvent({
            title,
            description: '',
            startsAt: new Date(starts).toISOString(),
            endsAt: new Date(ends).toISOString(),
            timezone: Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC',
            rrule,
            attendees: sendReminder ? [{
                email: recipientEmail.trim(), ...(ownEmail ? {userID: p.profile.userID} : {}),
                status: 'accepted'
            }] : [],
            reminders: sendReminder ? [{
                minutesBefore: reminderMinutes,
                inApp: inAppReminder && ownEmail,
                email: emailReminder
            }] : []
        });
        setTitle('');
        setStarts('');
        setEnds('')
    }
    return <><Header title="Календарь"
                     detail="События, повторения, участники и напоминания в выбранном пространстве."/>{p.error &&
        <p className="error">{p.error}</p>}
        <div className="product-layout">
            <section className="settings-card"><h2>Календари</h2>
                <form className="inline-form" onSubmit={createCalendar}><input aria-label="Название календаря"
                                                                               placeholder="Новый календарь"
                                                                               value={name}
                                                                               onChange={e => setName(e.target.value)}/>
                    <button className="primary small"><Plus size={16}/>Создать</button>
                </form>
                {p.calendars.map(v => <div className={'product-row ' + (p.selected === v.id ? 'selected' : '')}
                                           key={v.id}>
                    <button onClick={() => p.onSelect(v.id)}><CalendarDays
                        size={18}/><span><strong>{v.name}</strong><small>{v.timezone}</small></span></button>
                    <button className="icon-button danger" aria-label="Удалить"
                            onClick={() => void p.onDeleteCalendar(v.id)}><Trash2 size={15}/></button>
                </div>)}</section>
            <section className="settings-card"><h2>События</h2>{p.selected &&
                <form className="product-form" onSubmit={createEvent}><input placeholder="Название события"
                                                                             value={title}
                                                                             onChange={e => setTitle(e.target.value)}/>
                    <div className="form-row"><input aria-label="Начало" type="datetime-local" value={starts}
                                                     onChange={e => setStarts(e.target.value)}/><input
                        aria-label="Окончание" type="datetime-local" value={ends}
                        onChange={e => setEnds(e.target.value)}/></div>
                    <select value={rrule} onChange={e => setRrule(e.target.value)}>
                        <option value="">Без повторения</option>
                        <option value="FREQ=DAILY">Каждый день</option>
                        <option value="FREQ=WEEKLY">Каждую неделю</option>
                        <option value="FREQ=MONTHLY">Каждый месяц</option>
                    </select><input aria-label="Email для напоминания" type="email" placeholder="Email для напоминания"
                                    value={recipientEmail} onChange={e => setRecipientEmail(e.target.value)}/><select
                        aria-label="Когда напомнить" value={reminderMinutes}
                        onChange={e => setReminderMinutes(Number(e.target.value))}>
                        <option value={0}>В момент начала</option>
                        <option value={5}>За 5 минут</option>
                        <option value={15}>За 15 минут</option>
                        <option value={60}>За час</option>
                    </select><label className="check"><input type="checkbox" checked={emailReminder}
                                                             onChange={e => setEmailReminder(e.target.checked)}/>По
                        электронной почте</label><label className="check"><input type="checkbox" checked={inAppReminder}
                                                                                 onChange={e => setInAppReminder(e.target.checked)}/>В
                        приложении (для своего email)</label>
                    <button className="primary small">Добавить событие</button>
                </form>}{p.events.map(v => <div className="product-item" key={v.id}>
                <div>
                    <strong>{v.title}</strong><small>{new Date(v.startsAt).toLocaleString('ru-RU')}{v.rrule ? ' · повторяется' : ''}</small>
                </div>
                <button className="icon-button danger" onClick={() => void p.onDeleteEvent(v.id)}><Trash2 size={15}/>
                </button>
            </div>)}</section>
        </div>
    </>
}

export function PlannerView(p: {
    projects: Project[];
    selected: string;
    tasks: Task[];
    error: string;
    onSelect: (id: string) => void;
    onCreateProject: (name: string) => Promise<void>;
    onDeleteProject: (id: string) => Promise<void>;
    onCreateTask: (title: string) => Promise<void>;
    onToggleTask: (task: Task) => Promise<void>;
    onDeleteTask: (id: string) => Promise<void>
}) {
    const [name, setName] = useState(''), [title, setTitle] = useState('');
    return <><Header title="Планировщик"
                     detail="Проекты и задачи со сроками и синхронизацией с календарём."/>{p.error &&
        <p className="error">{p.error}</p>}
        <div className="product-layout">
            <section className="settings-card"><h2>Проекты</h2>
                <form className="inline-form" onSubmit={e => {
                    e.preventDefault();
                    if (name.trim()) void p.onCreateProject(name.trim()).then(() => setName(''))
                }}><input placeholder="Новый проект" value={name} onChange={e => setName(e.target.value)}/>
                    <button className="primary small"><Plus size={16}/>Создать</button>
                </form>
                {p.projects.map(v => <div className={'product-row ' + (p.selected === v.id ? 'selected' : '')}
                                          key={v.id}>
                    <button onClick={() => p.onSelect(v.id)}><CheckCircle2 size={18}/><strong>{v.name}</strong></button>
                    <button className="icon-button danger" onClick={() => void p.onDeleteProject(v.id)}><Trash2
                        size={15}/></button>
                </div>)}</section>
            <section className="settings-card"><h2>Задачи</h2>{p.selected &&
                <form className="inline-form" onSubmit={e => {
                    e.preventDefault();
                    if (title.trim()) void p.onCreateTask(title.trim()).then(() => setTitle(''))
                }}><input placeholder="Что нужно сделать?" value={title} onChange={e => setTitle(e.target.value)}/>
                    <button className="primary small">Добавить</button>
                </form>}{p.tasks.map(v => <div className={'task-row ' + (v.status === 'done' ? 'done' : '')} key={v.id}>
                <button className="task-check" aria-label="Изменить статус" onClick={() => void p.onToggleTask(v)}>
                    <CheckCircle2 size={20}/></button>
                <div><strong>{v.title}</strong><small>{v.priority} · {v.status}</small></div>
                <button className="icon-button danger" onClick={() => void p.onDeleteTask(v.id)}><Trash2 size={15}/>
                </button>
            </div>)}</section>
        </div>
    </>
}

export function NotificationsView(p: {
    items: Notification[];
    preferences: { inApp: boolean; email: boolean };
    error: string;
    onRead: (id: string) => Promise<void>;
    onPreferences: (v: { inApp: boolean; email: boolean }) => Promise<void>
}) {
    return <><Header title="Уведомления" detail="Единый inbox и настройки каналов доставки."/>{p.error &&
        <p className="error">{p.error}</p>}
        <div className="product-layout notifications-layout">
            <section className="settings-card"><h2>Inbox</h2>{p.items.length === 0 &&
                <p className="muted">Новых уведомлений нет.</p>}{p.items.map(v => <button
                className={'notification-row ' + (v.read ? 'read' : '')} key={v.id}
                onClick={() => !v.read && void p.onRead(v.id)}><Bell
                size={18}/><span><strong>{v.title}</strong><small>{v.body}</small><time>{new Date(v.createdAt).toLocaleString('ru-RU')}</time></span>
            </button>)}</section>
            <section className="settings-card"><h2>Каналы</h2><label className="check"><input type="checkbox"
                                                                                              checked={p.preferences.inApp}
                                                                                              onChange={e => void p.onPreferences({
                                                                                                  ...p.preferences,
                                                                                                  inApp: e.target.checked
                                                                                              })}/>В
                приложении</label><label className="check"><input type="checkbox" checked={p.preferences.email}
                                                                  onChange={e => void p.onPreferences({
                                                                      ...p.preferences,
                                                                      email: e.target.checked
                                                                  })}/>Электронная почта</label></section>
        </div>
    </>
}
