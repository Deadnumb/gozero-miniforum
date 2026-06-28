import React, { useState, useEffect } from 'react'
import { Routes, Route, Link, useNavigate, Navigate } from 'react-router-dom'
import LoginPage from './pages/LoginPage'
import RegisterPage from './pages/RegisterPage'
import HomePage from './pages/HomePage'
import ProfilePage from './pages/ProfilePage'

function App() {
  const [user, setUser] = useState(null)
  const [loading, setLoading] = useState(true)
  const navigate = useNavigate()

  useEffect(() => {
    const token = localStorage.getItem('token')
    if (token) {
      const saved = localStorage.getItem('user')
      if (saved) {
        try { setUser(JSON.parse(saved)) } catch {}
      }
      setLoading(false)
    } else {
      setLoading(false)
    }
  }, [])

  const handleLogout = () => {
    localStorage.removeItem('token')
    setUser(null)
    navigate('/login')
  }

  if (loading) return <div className="container" style={{ textAlign: 'center', marginTop: 40 }}>加载中...</div>

  return (
    <div>
      <nav className="navbar">
        <Link to="/"><h1>迷你论坛</h1></Link>
        <div>
          {user ? (
            <>
              <span>{user.nickname || user.username}</span>
              <Link to="/profile">个人</Link>
              <button className="btn-link" onClick={handleLogout} style={{ color: '#fff' }}>退出</button>
            </>
          ) : (
            <>
              <Link to="/login">登录</Link>
              <Link to="/register">注册</Link>
            </>
          )}
        </div>
      </nav>
      <div className="container">
        <Routes>
          <Route path="/" element={<HomePage user={user} />} />
          <Route path="/login" element={user ? <Navigate to="/" /> : <LoginPage onLogin={setUser} />} />
          <Route path="/register" element={user ? <Navigate to="/" /> : <RegisterPage />} />
          <Route path="/profile" element={user ? <ProfilePage user={user} setUser={setUser} /> : <Navigate to="/login" />} />
        </Routes>
      </div>
    </div>
  )
}

export default App
