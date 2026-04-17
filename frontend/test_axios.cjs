const axios = require('axios');
const API_URL = 'http://localhost:8040/api';
const $api = axios.create({ baseURL: API_URL });

console.log($api.getUri({ url: '/user/login' }));
