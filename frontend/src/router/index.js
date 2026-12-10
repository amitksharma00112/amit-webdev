import { createRouter, createWebHistory } from 'vue-router'
import HomeView from '../views/HomeView.vue'
import About from '../views/About.vue'
import Contact from '../views/Contact.vue'
import LearnView from '../views/LearnView.vue'
import CourseIndexView from '../views/CourseIndexView.vue'
import LessonView from '../views/LessonView.vue'
import AdminView from '../views/AdminView.vue'

const routes = [
  { path: '/', name: 'home', component: HomeView },
  { path: '/about', name: 'about', component: About },
  { path: '/contact', name: 'contact', component: Contact },
  { path: '/learn', name: 'learn', component: LearnView },
  { path: '/learn/:course', name: 'course-index', component: CourseIndexView },
  { path: '/learn/:course/:slug', name: 'lesson', component: LessonView },
  {path: '/admin',name: 'admin',component: AdminView,},
]

export default createRouter({
  history: createWebHistory(),
  routes,
})