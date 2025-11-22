import { createRouter, createWebHistory } from 'vue-router'

import Home from '../pages/Home.vue'
import LoveMaster from '../pages/LoveMaster.vue'
import SuperAgent from '../pages/SuperAgent.vue'
import FinancialAnalysis from '../pages/FinancialAnalysis.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', name: 'home', component: Home },
    { path: '/love', name: 'love', component: LoveMaster },
    { path: '/agent', name: 'agent', component: SuperAgent },
    { path: '/financial', name: 'financial', component: FinancialAnalysis }
  ]
})

export default router



