import {useLayoutEffect, useState} from 'react'
import {Outlet, useOutletContext} from 'react-router-dom'
import {subscribeModuleAccessDenied} from '../model/moduleAccess'
import {navigationURL} from '../model/hosts'
import {StateView} from '../views/StateView'
import type {ShellContext} from '../views/ShellView'

export function ModuleAccessBoundary({code}: { code: string }) {
    const [denied, setDenied] = useState(false)
    const context = useOutletContext<ShellContext>()

    useLayoutEffect(() => subscribeModuleAccessDenied(url => {
        if (url.startsWith(`/api/${code}/`)) setDenied(true)
    }), [code])

    if (denied) return <StateView title="Нет доступа к модулю"
                                  detail="Попросите владельца группы включить модуль в настройках доступов."
                                  action="На обзор" onAction={() => location.assign(navigationURL('/overview'))}/>
    return <Outlet context={context}/>
}
