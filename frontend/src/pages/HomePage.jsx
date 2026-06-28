import React, { useState, useEffect } from 'react'
import { listPosts, createPost, getScore } from '../api'

export default function HomePage({ user }) {
  const [posts, setPosts] = useState([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [title, setTitle] = useState('')
  const [content, setContent] = useState('')
  const [score, setScore] = useState(null)
  const [error, setError] = useState('')
  const size = 10

  const fetchPosts = () => {
    listPosts({ page, size }).then(res => {
      setPosts(res.data.list || [])
      setTotal(res.data.total || 0)
    }).catch(() => {})
  }

  const fetchScore = () => {
    if (user) getScore().then(res => setScore(res.data.score)).catch(() => {})
  }

  useEffect(() => { fetchPosts() }, [page])
  useEffect(() => { if (user) fetchScore() }, [user])

  const handlePost = async e => {
    e.preventDefault()
    if (!title.trim()) return
    setError('')
    try {
      await createPost({ title, content })
      setTitle('')
      setContent('')
      fetchPosts()
      fetchScore()
    } catch (err) {
      setError(err.response?.data || '发帖失败')
    }
  }

  return (
    <div>
      {user && (
        <div className="card">
          <h3 style={{ marginBottom: 12 }}>发新帖</h3>
          <form onSubmit={handlePost}>
            <div className="form-group">
              <input placeholder="标题" value={title} onChange={e => setTitle(e.target.value)} required />
            </div>
            <div className="form-group">
              <textarea rows={3} placeholder="内容（可选）" value={content} onChange={e => setContent(e.target.value)} />
            </div>
            {error && <div className="error">{error}</div>}
            <button type="submit" className="btn-primary">发布</button>
          </form>
        </div>
      )}

      <div className="card">
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 12 }}>
          <h3>帖子列表</h3>
          {score !== null && <span style={{ fontSize: 13, color: '#666' }}>积分: {score}</span>}
        </div>
        {posts.length === 0
          ? <p style={{ color: '#999', fontSize: 14 }}>暂无帖子</p>
          : posts.map(p => (
              <div className="post-item" key={p.id}>
                <h3>{p.title}</h3>
                {p.content && <p style={{ fontSize: 14, color: '#555', marginTop: 4 }}>{p.content}</p>}
                <div className="meta">{p.createdAt}</div>
              </div>
            ))
        }
        {total > size && (
          <div style={{ marginTop: 12, textAlign: 'center', fontSize: 13 }}>
            <button className="btn-link" disabled={page <= 1} onClick={() => setPage(p => p - 1)}>上一页</button>
            <span style={{ margin: '0 12px' }}>第 {page} / {Math.ceil(total / size)} 页</span>
            <button className="btn-link" disabled={page >= Math.ceil(total / size)} onClick={() => setPage(p => p + 1)}>下一页</button>
          </div>
        )}
      </div>
    </div>
  )
}
