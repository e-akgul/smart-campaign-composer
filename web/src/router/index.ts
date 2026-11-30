import { createRouter, createWebHistory, type Router, type RouterHistory } from 'vue-router'

import CampaignListView from '../views/CampaignListView.vue'
import CampaignView from '../views/CampaignView.vue'
import NewCampaignView from '../views/NewCampaignView.vue'
import NotFoundView from '../views/NotFoundView.vue'
import UnsubscribeView from '../views/UnsubscribeView.vue'

export const routes = [
  { path: '/', name: 'campaigns', component: CampaignListView },
  { path: '/kampanyalar/yeni', name: 'new-campaign', component: NewCampaignView },
  { path: '/kampanyalar/:id', name: 'campaign', component: CampaignView, props: true },
  { path: '/abonelik-iptal/:token', name: 'unsubscribe', component: UnsubscribeView, props: true },
  { path: '/:pathMatch(.*)*', name: 'not-found', component: NotFoundView },
]

export function createAppRouter(history: RouterHistory = createWebHistory()): Router {
  return createRouter({ history, routes })
}
