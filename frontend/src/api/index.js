import axios from 'axios'

const request = axios.create({
  baseURL: '/api',
  timeout: 10000,
})

request.interceptors.request.use(config => {
  const token = localStorage.getItem('token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

export function register(data) { return request.post('/user/register', data) }
export function login(data) { return request.post('/user/login', data) }
export function getProfile() { return request.get('/profile') }
export function updateProfile(data) { return request.put('/profile', data) }
export function createPost(data) { return request.post('/post/create', data) }
export function listPosts(params) { return request.get('/post/list', { params }) }
export function getScore() { return request.get('/score') }

export default request
