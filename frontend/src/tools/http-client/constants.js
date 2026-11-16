// HTTP Client 常量与配置定义

export const HTTP_METHODS = ['GET', 'POST', 'PUT', 'DELETE', 'PATCH', 'HEAD', 'OPTIONS']

export const METHOD_COLORS = {
  GET: '#10b981',
  POST: '#f59e0b',
  PUT: '#3b82f6',
  DELETE: '#ef4444',
  PATCH: '#8b5cf6',
  HEAD: '#64748b',
  OPTIONS: '#64748b',
}

export const PROJECT_GRADIENTS = [
  'linear-gradient(135deg, #0284c7 0%, #0369a1 100%)',
  'linear-gradient(135deg, #059669 0%, #047857 100%)',
  'linear-gradient(135deg, #7c3aed 0%, #6d28d9 100%)',
  'linear-gradient(135deg, #ea580c 0%, #c2410c 100%)',
  'linear-gradient(135deg, #db2777 0%, #be185d 100%)',
]

// 本地存储键名
export const STORAGE_PROJECTS_KEY = 'tb_apifox_projects'
export const STORAGE_ACTIVE_PROJ_KEY = 'tb_apifox_active_proj'
export const STORAGE_ACTIVE_API_KEY = 'tb_apifox_active_api'
export const STORAGE_HISTORY_KEY = 'tb_apifox_history'
export const STORAGE_VIEW_KEY = 'tb_apifox_current_view'

// 默认项目生成器
export function createDefaultProject() {
  const pId = 'proj_' + Date.now()
  const devEnvId = 'env_dev'
  return {
    id: pId,
    name: '示例项目',
    colorIdx: 0,
    desc: '包含常用 GET、POST、JSON 接口与环境调试示例',
    activeEnvId: devEnvId,
    environments: [
      {
        id: devEnvId,
        name: '开发环境',
        baseUrl: 'https://httpbin.org',
        headers: [
          { key: 'Accept', value: 'application/json', enabled: true, desc: '全局默认接受 JSON' },
          { key: '', value: '', enabled: true, desc: '' },
        ],
        params: [
          { key: 'platform', value: 'desktop', enabled: true, desc: '全局平台标识' },
          { key: '', value: '', enabled: true, desc: '' },
        ],
        variables: [
          { key: 'token', value: 'sample_dev_token_888', enabled: true, desc: '开发临时鉴权凭证' },
          { key: '', value: '', enabled: true, desc: '' },
        ],
      },
      {
        id: 'env_test',
        name: '测试环境',
        baseUrl: 'https://test-api.example.com',
        headers: [{ key: '', value: '', enabled: true, desc: '' }],
        params: [{ key: '', value: '', enabled: true, desc: '' }],
        variables: [{ key: '', value: '', enabled: true, desc: '' }],
      },
      {
        id: 'env_prod',
        name: '生产环境',
        baseUrl: 'https://api.example.com',
        headers: [{ key: '', value: '', enabled: true, desc: '' }],
        params: [{ key: '', value: '', enabled: true, desc: '' }],
        variables: [{ key: '', value: '', enabled: true, desc: '' }],
      },
    ],
    history: [],
    tree: [
      {
        id: 'folder_1',
        type: 'folder',
        name: '基础接口示例',
        expanded: true,
        children: [
          {
            id: 'api_1',
            type: 'api',
            name: 'GET 基础数据',
            method: 'GET',
            url: '/get',
            queryParams: [
              { key: 'page', value: '1', enabled: true, desc: '页码' },
              { key: 'limit', value: '20', enabled: true, desc: '每页条数' },
            ],
            headers: [
              { key: 'Accept', value: 'application/json', enabled: true, desc: '' },
            ],
            bodyType: 'none',
            rawBody: '',
            formData: [],
            urlEncodedData: [],
            authType: 'none',
            timeoutMs: 15000,
            followRedirects: true,
            insecureSkipVerify: false,
          },
          {
            id: 'api_2',
            type: 'api',
            name: 'POST 提交 JSON',
            method: 'POST',
            url: '/post',
            queryParams: [],
            headers: [
              { key: 'Content-Type', value: 'application/json', enabled: true, desc: '' },
            ],
            bodyType: 'json',
            rawBody: JSON.stringify({ name: 'Toolbox HTTP Client', version: '1.0.0', author: 'Go + Vue' }, null, 2),
            formData: [],
            urlEncodedData: [],
            authType: 'bearer',
            bearerToken: 'sample_token_xyz_888',
            timeoutMs: 15000,
            followRedirects: true,
            insecureSkipVerify: false,
          },
        ],
      },
      {
        id: 'folder_2',
        type: 'folder',
        name: '表单与延时测试',
        expanded: false,
        children: [
          {
            id: 'api_3',
            type: 'api',
            name: '表单提交 (Form-Data)',
            method: 'POST',
            url: '/post',
            queryParams: [],
            headers: [],
            bodyType: 'form-data',
            rawBody: '',
            formData: [
              { key: 'title', value: '新文章', enabled: true, desc: '标题' },
              { key: 'category', value: 'Tech', enabled: true, desc: '分类' },
            ],
            urlEncodedData: [],
            authType: 'none',
            timeoutMs: 15000,
            followRedirects: true,
            insecureSkipVerify: false,
          },
        ],
      },
    ],
  }
}
