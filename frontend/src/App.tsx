import {Navigate, Route, Routes} from 'react-router-dom'
import {AuthPresenter} from './presenters/AuthPresenter'
import {DocumentsPresenter, NewDocumentPresenter} from './presenters/DocumentsPresenter'
import {EditorPresenter} from './presenters/EditorPresenter'
import {ProfilePresenter} from './presenters/ProfilePresenter'
import {ShellPresenter} from './presenters/ShellPresenter'
import {GroupsPresenter} from './presenters/GroupsPresenter'
import {ShortlinkPresenter} from './presenters/ShortlinkPresenter'
import {PublicationPresenter} from './presenters/PublicationPresenter'
import {OverviewView} from './views/OverviewView'
import {CalendarPresenter} from './presenters/CalendarPresenter'
import {PlannerPresenter} from './presenters/PlannerPresenter'
import {NotificationsPresenter} from './presenters/NotificationsPresenter'
import {moduleForHost} from './model/hosts'
import {ModuleAccessBoundary} from './presenters/ModuleAccessBoundary'

export default function App() {
    const defaultPath = moduleForHost(location.hostname)?.frontendRoute ?? '/overview'
    return <Routes>
        <Route path="/" element={<Navigate to={defaultPath} replace/>}/>
        <Route path="/login" element={<AuthPresenter/>}/>
        <Route element={<ShellPresenter/>}>
            <Route path="/overview" element={<OverviewView/>}/>
            <Route element={<ModuleAccessBoundary key="editor" code="editor"/>}>
                <Route path="/documents" element={<DocumentsPresenter/>}/>
                <Route path="/documents/new" element={<NewDocumentPresenter/>}/>
                <Route path="/documents/:id" element={<EditorPresenter/>}/>
            </Route>
            <Route path="/profile" element={<ProfilePresenter/>}/>
            <Route path="/groups" element={<GroupsPresenter/>}/>
            <Route element={<ModuleAccessBoundary key="shortlink" code="shortlink"/>}>
                <Route path="/shortlinks" element={<ShortlinkPresenter/>}/>
            </Route>
            <Route element={<ModuleAccessBoundary key="publication" code="publication"/>}>
                <Route path="/publications" element={<PublicationPresenter/>}/>
            </Route>
            <Route element={<ModuleAccessBoundary key="calendar" code="calendar"/>}>
                <Route path="/calendar" element={<CalendarPresenter/>}/>
            </Route>
            <Route element={<ModuleAccessBoundary key="planner" code="planner"/>}>
                <Route path="/planner" element={<PlannerPresenter/>}/>
            </Route>
            <Route path="/notifications" element={<NotificationsPresenter/>}/>
        </Route>
        <Route path="*" element={<Navigate to={defaultPath} replace/>}/>
    </Routes>
}
