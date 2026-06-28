import React, { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { register } from '../api'

export default function RegisterPage() {
  const [form, setForm] = useState({ username: '', password: '', nickname: '', email: '' })
  const [error, setError] = useState('')
  const [ok, setOk] = useState('')
  const navigate = useNavigate()

  const handleSubmit = async e => {
    e.preventDefault()
    setError('')
    try {
      await register(form)
      setOk('注册成功，即将跳转到登录页...')
      setTimeout(() => navigate('/login'), 1500)
    } catch (err) {
      setError(err.response?.data || '注册失败')
    }
  }

  return (
    <div className="card" style={{ maxWidth: 400, margin: '40px auto' }}>
      <h2 style={{ marginBottom: 20 }}>注册</h2>
      <form onSubmit={handleSubmit}>
        <div className="form-group">
          <label>用户名 *</label>
          <input value={form.username} onChange={e => setForm({ ...form, username: e.target.value })} required />
        </div>
        <div className="form-group">
          <label>密码 *</label>
          <input type="password" value={form.password} onChange={e => setForm({ ...form, password: e.target.value })} required />
        </div>
        <div className="form-group">
          <label>昵称</label>
          <input value={form.nickname} onChange={e => setForm({ ...form, nickname: e.target.value })} />
        </div>
        <div className="form-group">
          <label>邮箱</label>
          <input type="email" value={form.email} onChange={e => setForm({ ...form, email: e.target.value })} />
        </div>
        {error && <div className="error">{error}</div>}
        {ok && <div className="success">{ok}</div>}
        <button type="submit" className="btn-primary" style={{ width: '100%', marginTop: 8 }}>注册</button>
      </form>
      <p style={{ marginTop: 12, fontSize: 13, textAlign: 'center' }}>
        已有账号？<Link to="/login">登录</Link>
      </p>
    </div>
  )
}
