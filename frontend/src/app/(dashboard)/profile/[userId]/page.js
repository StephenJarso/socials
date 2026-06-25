'use client'

import { useEffect, useState } from 'react'

export default function Page({ params }) {
  const userId = params?.userId
  const [state, setState] = useState({ status: 'loading', data: null, error: null })
  const [listOpen, setListOpen] = useState(false)
  const [listType, setListType] = useState('followers')
  const [listState, setListState] = useState({
    status: 'idle',
    users: [],
    page: 1,
    perPage: 20,
    total: 0,
    error: null,
    locked: false,
  })
  const [toggling, setToggling] = useState(false)
  const [isPublic, setIsPublic] = useState(false)

  useEffect(() => {
    if (!userId) return
    let mounted = true
    setState({ status: 'loading', data: null, error: null })

    fetch(`/api/users?id=${userId}`, { credentials: 'include' })
      .then(async (res) => {
        const contentType = res.headers.get('content-type') || ''
        const payload = contentType.includes('application/json') ? await res.json() : { message: await res.text() }
        if (!res.ok) throw { status: res.status, payload }
        return payload
      })
      .then((data) => {
        if (mounted) {
          setState({ status: 'ready', data, error: null })
          setIsPublic(Boolean(data.is_public))
        }
      })
      .catch((err) => {
        if (mounted) setState({ status: 'error', data: null, error: err })
      })

    return () => {
      mounted = false
    }
  }, [userId])

  const openList = (type) => {
    setListType(type)
    setListOpen(true)
    if (state.data?.locked) {
      setListState({ status: 'locked', users: [], page: 1, perPage: 20, total: 0, error: null, locked: true })
      return
    }
    fetchFollowList(type, 1, true)
  }

  const closeList = () => {
    setListOpen(false)
    setListState({ status: 'idle', users: [], page: 1, perPage: 20, total: 0, error: null, locked: false })
  }

  const fetchFollowList = async (type, page = 1, reset = false) => {
    if (!userId) return
    setListState((prev) => ({ ...prev, status: 'loading', error: null }))

    try {
      const res = await fetch(`/api/users/${type}?id=${userId}&page=${page}&per_page=20`, { credentials: 'include' })
      const contentType = res.headers.get('content-type') || ''
      const payload = contentType.includes('application/json') ? await res.json() : { message: await res.text() }

      if (!res.ok) {
        if (res.status === 403) {
          setListState({ status: 'locked', users: [], page: 1, perPage: 20, total: 0, error: null, locked: true })
          return
        }
        throw new Error(payload?.message || 'Unable to load list')
      }

      setListState((prev) => ({
        status: 'ready',
        users: reset ? payload.users : [...prev.users, ...(payload.users || [])],
        page: payload.page || page,
        perPage: payload.per_page || 20,
        total: payload.total_count || 0,
        error: null,
        locked: false,
      }))
    } catch (err) {
      setListState({ status: 'error', users: [], page: 1, perPage: 20, total: 0, error: err.message || 'Unable to load list', locked: false })
    }
  }

  const loadMore = () => {
    if (listState.status === 'loading' || listState.users.length >= listState.total) return
    fetchFollowList(listType, listState.page + 1, false)
  }

  if (state.status === 'loading') return <div className="p-4">Loading profile...</div>
  if (state.status === 'error') {
    const msg = state.error?.payload?.message || state.error?.message || 'Unknown error'
    return <div className="p-4 text-red-600">Error loading profile: {msg}</div>
  }

  const u = state.data
  if (!u) return <div className="p-4">No profile data available.</div>

  if (u.locked) {
    return (
      <div className="p-6 max-w-2xl">
        <div className="flex items-center space-x-4">
          <div className="w-20 h-20 bg-gray-200 rounded-full flex items-center justify-center text-xl text-gray-700">{u.first_name?.[0] || 'U'}</div>
          <div>
            <h1 className="text-2xl font-semibold">{u.first_name} {u.last_name}</h1>
            <div className="text-sm text-gray-500">🔒 Private profile</div>
          </div>
        </div>

        <div className="mt-4 grid grid-cols-2 gap-3">
          <button onClick={() => openList('followers')} className="rounded-xl border border-gray-200 p-4 text-left hover:border-blue-500 transition">
            <div className="text-2xl font-semibold">{u.follower_count ?? 0}</div>
            <div className="text-sm text-gray-500">Followers</div>
          </button>
          <button onClick={() => openList('following')} className="rounded-xl border border-gray-200 p-4 text-left hover:border-blue-500 transition">
            <div className="text-2xl font-semibold">{u.following_count ?? 0}</div>
            <div className="text-sm text-gray-500">Following</div>
          </button>
        </div>

        <div className="mt-4 text-gray-500">This profile is private. Follow to request access.</div>

        {listOpen && (
          <div className="fixed inset-0 z-50 bg-black/40 flex items-center justify-center p-4">
            <div className="w-full max-w-xl rounded-2xl bg-white shadow-xl overflow-hidden">
              <div className="flex items-center justify-between border-b px-4 py-3">
                <div>
                  <h2 className="text-lg font-semibold">{listType === 'followers' ? 'Followers' : 'Following'}</h2>
                  <div className="text-xs text-gray-500">Private profile list is locked.</div>
                </div>
                <button onClick={closeList} className="text-sm text-gray-600 hover:text-gray-900">Close</button>
              </div>
              <div className="p-4 text-gray-600">This profile is private. Follow to see membership details.</div>
            </div>
          </div>
        )}
      </div>
    )
  }

  const listLabel = listType === 'followers' ? 'Followers' : 'Following'

  return (
    <div className="p-6 max-w-2xl">
      <div className="flex items-center justify-between">
        <div className="flex items-center space-x-4">
          <div className="w-20 h-20 bg-gray-200 rounded-full flex items-center justify-center text-xl text-gray-700">{u.first_name?.[0] || 'U'}</div>
          <div>
            <h1 className="text-2xl font-semibold">{u.first_name} {u.last_name}</h1>
            {u.nickname && <div className="text-sm text-gray-500">@{u.nickname}</div>}
          </div>
        </div>

        {u.is_owner && (
          <div className="flex items-center space-x-2">
            <label className="text-sm text-gray-600">Public</label>
            <button onClick={onToggle} disabled={toggling} className="p-2 bg-gray-100 rounded">
              {isPublic ? '🔓' : '🔒'}
            </button>
          </div>
        )}
      </div>

      <div className="mt-4 grid grid-cols-2 gap-3">
        <button onClick={() => openList('followers')} className="rounded-xl border border-gray-200 p-4 text-left hover:border-blue-500 transition">
          <div className="text-2xl font-semibold">{u.follower_count ?? 0}</div>
          <div className="text-sm text-gray-500">Followers</div>
        </button>
        <button onClick={() => openList('following')} className="rounded-xl border border-gray-200 p-4 text-left hover:border-blue-500 transition">
          <div className="text-2xl font-semibold">{u.following_count ?? 0}</div>
          <div className="text-sm text-gray-500">Following</div>
        </button>
      </div>

      {u.about_me ? (
        <div className="mt-4 text-gray-800">{u.about_me}</div>
      ) : (
        <div className="mt-4 text-gray-500 italic">No bio provided.</div>
      )}

      {listOpen && (
        <div className="fixed inset-0 z-50 bg-black/40 flex items-center justify-center p-4">
          <div className="w-full max-w-xl rounded-2xl bg-white shadow-xl overflow-hidden">
            <div className="flex items-center justify-between border-b px-4 py-3">
              <div>
                <h2 className="text-lg font-semibold">{listLabel}</h2>
                <div className="text-xs text-gray-500">{u.follower_count ?? 0} followers · {u.following_count ?? 0} following</div>
              </div>
              <button onClick={closeList} className="text-sm text-gray-600 hover:text-gray-900">Close</button>
            </div>

            <div className="max-h-[70vh] overflow-y-auto p-4">
              {listState.status === 'loading' && (
                <div className="space-y-3">
                  {[1, 2, 3].map((n) => (
                    <div key={n} className="h-16 rounded-xl bg-gray-100 animate-pulse" />
                  ))}
                </div>
              )}

              {listState.status === 'locked' && (
                <div className="rounded-xl border border-gray-200 bg-gray-50 p-6 text-sm text-gray-600">
                  This list is locked because the profile is private. Follow to unlock it.
                </div>
              )}

              {listState.status === 'error' && (
                <div className="rounded-xl border border-red-200 bg-red-50 p-6 text-sm text-red-700">
                  {listState.error || 'Unable to load list.'}
                </div>
              )}

              {listState.status === 'ready' && listState.users.length === 0 && (
                <div className="rounded-xl border border-gray-200 bg-gray-50 p-6 text-sm text-gray-600">
                  {listType === 'followers' ? 'No followers yet.' : 'No users followed yet.'}
                </div>
              )}

              {listState.status === 'ready' && listState.users.length > 0 && (
                <div className="space-y-2">
                  {listState.users.map((item) => (
                    <a
                      key={item.id}
                      href={`/profile/${item.id}`}
                      className="flex items-center justify-between rounded-xl border border-gray-200 p-3 text-left hover:border-blue-500 transition"
                    >
                      <div>
                        <div className="font-medium text-gray-900">{item.first_name} {item.last_name}</div>
                        <div className="text-xs text-gray-500">{item.nickname ? `@${item.nickname}` : 'View profile'}</div>
                      </div>
                      <div className="text-sm text-blue-600">View</div>
                    </a>
                  ))}
                </div>
              )}

              {listState.status === 'ready' && listState.users.length > 0 && listState.users.length < listState.total && (
                <div className="mt-4 flex justify-center">
                  <button
                    onClick={loadMore}
                    disabled={listState.status === 'loading'}
                    className="rounded-full bg-blue-600 px-4 py-2 text-white hover:bg-blue-700 disabled:opacity-50"
                  >
                    Load more
                  </button>
                </div>
              )}
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
