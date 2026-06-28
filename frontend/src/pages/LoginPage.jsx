import React, { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { login } from '../api'

export default function LoginPage({ onLogin }) {
  const [form, setForm] = useState({ username: '', password: '' })
  const [error, setError] = useState('')
  const navigate = useNavigate()

  const handleSubmit = async e => {
    e.preventDefault()
    setError('')
    try {
      const res = await login(form)
      localStorage.setItem('token', res.data.token)
      const userInfo = { username: res.data.username, nickname: res.data.nickname }
      localStorage.setItem('user', JSON.stringify(userInfo))
      onLogin(userInfo)
      navigate('/')
    } catch (err) {
      setError(err.response?.data || '登录失败')
    }
  }

  return (
    <div className="card" style={{ maxWidth: 400, margin: '40px auto' }}>
      <h2 style={{ marginBottom: 20 }}>登录</h2>
      <form onSubmit={handleSubmit}>
        <div className="form-group">
          <label>用户名</label>
          <input value={form.username} onChange={e => setForm({ ...form, username: e.target.value })} required />
        </div>
        <div className="form-group">
          <label>密码</label>
          <input type="password" value={form.password} onChange={e => setForm({ ...form, password: e.target.value })} required />
        </div>
        {error && <div className="error">{error}</div>}
        <button type="submit" className="btn-primary" style={{ width: '100%', marginTop: 8 }}>登录</button>
      </form>
      <p style={{ marginTop: 12, fontSize: 13, textAlign: 'center' }}>
        还没有账号？<Link to="/register">注册</Link>
      </p>
    </div>
  )
}
