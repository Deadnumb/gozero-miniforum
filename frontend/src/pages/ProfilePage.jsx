import React, { useState, useEffect } from 'react'
import { useNavigate } from 'react-router-dom'
import { getProfile, updateProfile, getScore } from '../api'

export default function ProfilePage({ user, setUser }) {
  const [profile, setProfile] = useState({ bio: '', location: '', website: '', birthday: '' })
  const [form, setForm] = useState({ bio: '', location: '', website: '', birthday: '' })
  const [score, setScore] = useState(null)
  const [editing, setEditing] = useState(false)
  const [msg, setMsg] = useState('')
  const navigate = useNavigate()

  useEffect(() => {
    getScore().then(res => setScore(res.data.score)).catch(() => {})
    getProfile().then(res => {
      setProfile(res.data)
      setForm({ bio: res.data.bio, location: res.data.location, website: res.data.website, birthday: res.data.birthday })
    }).catch(() => {})
  }, [])

  const handleSave = async e => {
    e.preventDefault()
    setMsg('')
    try {
      const res = await updateProfile(form)
      if (res.data.ok) {
        setProfile({ ...profile, ...form })
        setEditing(false)
        setMsg('保存成功')
      }
    } catch (err) {
      setMsg('保存失败')
    }
  }

  return (
    <div>
      <div className="card" style={{ maxWidth: 500, margin: '0 auto' }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
          <h2>个人资料</h2>
          {score !== null && <span style={{ fontSize: 14, color: '#999' }}>积分: {score}</span>}
        </div>

        {!editing ? (
          <div>
            <p><strong>用户名：</strong>{user?.username}</p>
            <p><strong>昵称：</strong>{user?.nickname || '-'}</p>
            <p><strong>简介：</strong>{profile.bio || '-'}</p>
            <p><strong>所在地：</strong>{profile.location || '-'}</p>
            <p><strong>网站：</strong>{profile.website ? <a href={profile.website} target="_blank">{profile.website}</a> : '-'}</p>
            <p><strong>生日：</strong>{profile.birthday || '-'}</p>
            {msg && <div className="success">{msg}</div>}
            <button className="btn-primary" style={{ marginTop: 12 }} onClick={() => setEditing(true)}>编辑资料</button>
          </div>
        ) : (
          <form onSubmit={handleSave}>
            <div className="form-group">
              <label>简介</label>
              <textarea rows={2} value={form.bio} onChange={e => setForm({ ...form, bio: e.target.value })} />
            </div>
            <div className="form-group">
              <label>所在地</label>
              <input value={form.location} onChange={e => setForm({ ...form, location: e.target.value })} />
            </div>
            <div className="form-group">
              <label>个人网站</label>
              <input value={form.website} onChange={e => setForm({ ...form, website: e.target.value })} />
            </div>
            <div className="form-group">
              <label>生日</label>
              <input type="date" value={form.birthday} onChange={e => setForm({ ...form, birthday: e.target.value })} />
            </div>
            {msg && <div className={msg === '保存成功' ? 'success' : 'error'}>{msg}</div>}
            <div style={{ marginTop: 12 }}>
              <button type="submit" className="btn-primary">保存</button>
              <button type="button" style={{ marginLeft: 8 }} onClick={() => { setEditing(false); setForm(profile) }}>取消</button>
            </div>
          </form>
        )}
      </div>
    </div>
  )
}
