'use client'

import { useEffect, useState } from 'react'

const initialFormState = {
  firstName: '',
  lastName: '',
  nickname: '',
  aboutMe: '',
}

export default function Page({ params }) {
  const userId = params?.userId
  const [state, setState] = useState({ status: 'loading', data: null, error: null })
  const [form, setForm] = useState(initialFormState)
  const [avatarUrl, setAvatarUrl] = useState(null)
  const [avatarPreview, setAvatarPreview] = useState(null)
  const [saving, setSaving] = useState(false)
  const [uploading, setUploading] = useState(false)
  const [message, setMessage] = useState('')
  const [avatarMessage, setAvatarMessage] = useState('')
  const [isPublic, setIsPublic] = useState(false)
  const [toggling, setToggling] = useState(false)

  useEffect(() => {
    if (!userId) return

    let mounted = true
    setState({ status: 'loading', data: null, error: null })
    setMessage('')
    setAvatarMessage('')
    setAvatarPreview(null)

    fetch(`/api/users?id=${userId}`, { credentials: 'include' })
      .then(async (res) => {
        const contentType = res.headers.get('content-type') || ''
        const payload = contentType.includes('application/json') ? await res.json() : { message: await res.text() }
        if (!res.ok) throw { status: res.status, payload }
        return payload
      })
      .then((data) => {
        if (!mounted) return
        setState({ status: 'ready', data, error: null })
        setForm({
          firstName: data.first_name || '',
          lastName: data.last_name || '',
          nickname: data.nickname || '',
          aboutMe: data.about_me || '',
        })
        setAvatarUrl(data.avatar_image_url || null)
        setIsPublic(Boolean(data.is_public))
      })
      .catch((err) => {
        if (mounted) setState({ status: 'error', data: null, error: err })
      })

    return () => {
      mounted = false
    }
  }, [userId])

  useEffect(() => {
    return () => {
      if (avatarPreview) {
        URL.revokeObjectURL(avatarPreview)
      }
    }
  }, [avatarPreview])

  if (state.status === 'loading') return <div className="p-4">Loading profile...</div>

  if (state.status === 'error') {
    const msg = state.error?.payload?.message || state.error?.message || 'Unknown error'
    return <div className="p-4 text-red-600">Error loading profile: {msg}</div>
  }

  const u = state.data
  if (!u) return <div className="p-4">No profile data available.</div>

  const avatarSrc = avatarPreview || avatarUrl || null

  if (u.locked) {
    return (
      <div className="p-6 max-w-2xl">
        <div className="flex items-center space-x-4">
          <div className="w-20 h-20 bg-gray-200 rounded-full flex items-center justify-center text-xl text-gray-700">
            {u.first_name?.[0] || 'U'}
          </div>
          <div>
            <h1 className="text-2xl font-semibold">{u.first_name} {u.last_name}</h1>
            <div className="text-sm text-gray-500">🔒 Private profile</div>
          </div>
        </div>
        <div className="mt-4 text-gray-500">This profile is private. Follow to request access.</div>
      </div>
    )
  }

  const onToggle = async () => {
    if (!u.is_owner || toggling) return

    const next = !isPublic
    setIsPublic(next)
    setToggling(true)

    try {
      const res = await fetch('/api/users/visibility', {
        method: 'POST',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ is_public: next }),
      })
      if (!res.ok) throw new Error('Failed to update visibility')
    } catch (err) {
      setIsPublic(!next)
      alert('Failed to update visibility')
    } finally {
      setToggling(false)
    }
  }

  const handleInputChange = (event) => {
    const { name, value } = event.target
    setForm((prev) => ({ ...prev, [name]: value }))
  }

  const handleSave = async (event) => {
    event.preventDefault()
    if (saving) return

    setSaving(true)
    setMessage('')

    try {
      const res = await fetch('/api/users/me', {
        method: 'PUT',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          first_name: form.firstName,
          last_name: form.lastName,
          nickname: form.nickname,
          about_me: form.aboutMe,
        }),
      })
      const payload = await res.json()
      if (!res.ok) throw payload

      setState((prev) => ({
        ...prev,
        data: {
          ...prev.data,
          ...payload,
        },
      }))
      setAvatarUrl(payload.avatar_image_url || avatarUrl)
      setMessage('Profile updated successfully.')
    } catch (error) {
      setMessage('Could not save profile. Please try again.')
    } finally {
      setSaving(false)
    }
  }

  const handleAvatarChange = async (event) => {
    const file = event.target.files?.[0]
    if (!file) return

    const previewUrl = URL.createObjectURL(file)
    setAvatarPreview(previewUrl)
    setAvatarMessage('Uploading avatar...')
    setUploading(true)

    const formData = new FormData()
    formData.append('avatar', file)

    try {
      const res = await fetch('/api/users/me/avatar', {
        method: 'POST',
        credentials: 'include',
        body: formData,
      })
      const payload = await res.json()
      if (!res.ok) throw payload

      setAvatarUrl(payload.avatar_image_url || null)
      setState((prev) => ({
        ...prev,
        data: {
          ...prev.data,
          avatar_image_id: payload.avatar_image_id,
          avatar_image_url: payload.avatar_image_url,
        },
      }))
      setAvatarMessage('Avatar uploaded successfully.')
    } catch (err) {
      setAvatarMessage('Failed to upload avatar. Please try a different image.')
    } finally {
      setUploading(false)
    }
  }

  return (
    <div className="p-6 max-w-2xl space-y-6">
      <div className="flex items-start justify-between gap-6">
        <div className="flex items-center gap-4">
          {avatarSrc ? (
            <img src={avatarSrc} alt="Profile avatar" className="w-24 h-24 rounded-full object-cover" />
          ) : (
            <div className="w-24 h-24 rounded-full bg-gray-200 flex items-center justify-center text-3xl text-gray-700">
              {u.first_name?.[0] || 'U'}
            </div>
          )}
          <div>
            <h1 className="text-3xl font-semibold">{u.first_name} {u.last_name}</h1>
            {u.nickname && <div className="text-sm text-gray-500">@{u.nickname}</div>}
          </div>
        </div>

        {u.is_owner && (
          <div className="flex flex-col items-end gap-2">
            <button
              type="button"
              onClick={onToggle}
              disabled={toggling}
              className="rounded-md border border-gray-300 bg-white px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-60"
            >
              {isPublic ? 'Public profile' : 'Private profile'}
            </button>
            <span className="text-sm text-gray-500">{isPublic ? 'Visible to all users' : 'Only followers can view'}</span>
          </div>
        )}
      </div>

      {u.about_me ? (
        <div className="rounded-lg border border-gray-200 bg-white p-4 text-gray-800">{u.about_me}</div>
      ) : (
        <div className="rounded-lg border border-dashed border-gray-300 bg-white p-4 text-gray-500 italic">No bio provided.</div>
      )}

      {u.is_owner && (
        <form onSubmit={handleSave} className="space-y-6 rounded-lg border border-gray-200 bg-white p-6 shadow-sm">
          <div>
            <label className="mb-2 block text-sm font-semibold text-gray-700">Avatar</label>
            <div className="flex flex-col gap-2">
              <input type="file" accept="image/*" onChange={handleAvatarChange} disabled={uploading} />
              {avatarMessage && <p className="text-sm text-gray-500">{avatarMessage}</p>}
            </div>
          </div>

          <div className="grid gap-4 sm:grid-cols-2">
            <label className="block">
              <span className="text-sm font-semibold text-gray-700">First name</span>
              <input
                name="firstName"
                value={form.firstName}
                onChange={handleInputChange}
                className="mt-1 block w-full rounded-md border border-gray-300 bg-white px-3 py-2 text-gray-900 shadow-sm focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-200"
              />
            </label>
            <label className="block">
              <span className="text-sm font-semibold text-gray-700">Last name</span>
              <input
                name="lastName"
                value={form.lastName}
                onChange={handleInputChange}
                className="mt-1 block w-full rounded-md border border-gray-300 bg-white px-3 py-2 text-gray-900 shadow-sm focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-200"
              />
            </label>
          </div>

          <label className="block">
            <span className="text-sm font-semibold text-gray-700">Nickname</span>
            <input
              name="nickname"
              value={form.nickname}
              onChange={handleInputChange}
              className="mt-1 block w-full rounded-md border border-gray-300 bg-white px-3 py-2 text-gray-900 shadow-sm focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-200"
              placeholder="Optional handle"
            />
          </label>

          <label className="block">
            <span className="text-sm font-semibold text-gray-700">About me</span>
            <textarea
              name="aboutMe"
              value={form.aboutMe}
              onChange={handleInputChange}
              rows={4}
              className="mt-1 block w-full rounded-md border border-gray-300 bg-white px-3 py-2 text-gray-900 shadow-sm focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-200"
              placeholder="Write a short bio that describes yourself."
            />
          </label>

          <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
            {message && <p className="text-sm text-green-600">{message}</p>}
            <button
              type="submit"
              disabled={saving}
              className="inline-flex items-center justify-center rounded-md bg-blue-600 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-blue-700 disabled:opacity-60"
            >
              {saving ? 'Saving...' : 'Save profile'}
            </button>
          </div>
        </form>
      )}
    </div>
  )
}
