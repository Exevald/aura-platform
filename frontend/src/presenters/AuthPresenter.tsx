import {useCallback, useEffect, useState} from 'react'
import {useNavigate} from 'react-router-dom'
import {api, ApiError} from '../model/api'
import {sessionCoordinator} from '../model/session'
import {type AuthSubmission, AuthView} from '../views/AuthView'
import {StateView} from '../views/StateView'
import {errorMessage} from './error'
import {loginURL, rootHost, safeReturnURL} from '../model/hosts'

export function AuthPresenter() {
    const navigate = useNavigate()
    const [registering, setRegistering] = useState(false)
    const [error, setError] = useState('')
    const [busy, setBusy] = useState(false)
    const [checkingSession, setCheckingSession] = useState(true)

    const finishSignIn = useCallback(() => {
        const target = safeReturnURL(new URLSearchParams(location.search).get('return'))
        if (location.hostname === rootHost() && target.origin === location.origin) {
            navigate(target.pathname + target.search + target.hash, {replace: true})
        } else {
            location.replace(target.toString())
        }
    }, [navigate])

    useEffect(() => {
        if (location.hostname !== rootHost()) {
            location.replace(loginURL(location.href))
            return
        }
        let active = true
        const revalidate = () => {
            api.me().then(() => {
                if (active) finishSignIn()
            }).catch((reason: unknown) => {
                if (!active) return
                if (!(reason instanceof ApiError && reason.status === 401)) setError(errorMessage(reason))
                setCheckingSession(false)
            })
        }
        const unsubscribe = sessionCoordinator.subscribe(event => {
            if (event === 'authenticated') finishSignIn()
        })
        revalidate()
        const onVisible = () => {
            if (document.visibilityState === 'visible') revalidate()
        }
        window.addEventListener('focus', revalidate)
        document.addEventListener('visibilitychange', onVisible)
        return () => {
            active = false
            unsubscribe()
            window.removeEventListener('focus', revalidate)
            document.removeEventListener('visibilitychange', onVisible)
        }
    }, [finishSignIn])

    async function submit(values: AuthSubmission) {
        setBusy(true)
        setError('')
        try {
            if (registering) await api.register(values)
            else await api.login(values.login, values.password, values.rememberMe)
            sessionCoordinator.publish('authenticated')
        } catch (reason: unknown) {
            setError(errorMessage(reason))
        } finally {
            setBusy(false)
        }
    }

    if (checkingSession) return <StateView title="Проверяем сессию…"/>
    return <AuthView registering={registering} busy={busy} error={error} onSubmit={submit}
                     onToggleMode={() => {
                         setRegistering(value => !value);
                         setError('')
                     }}/>
}
