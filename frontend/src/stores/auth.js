import { ref, computed } from 'vue'

// 简单的状态管理
const user = ref(null)
const token = ref(localStorage.getItem('token'))

export function useAuthStore() {
    const isLoggedIn = computed(() => !!token.value)

    const login = (userData, userToken) => {
        user.value = userData
        token.value = userToken
        localStorage.setItem('token', userToken)
        localStorage.setItem('user', JSON.stringify(userData))
    }

    const logout = () => {
        user.value = null
        token.value = null
        localStorage.removeItem('token')
        localStorage.removeItem('user')
    }

    const updateUser = (userData) => {
        user.value = userData
        localStorage.setItem('user', JSON.stringify(userData))
    }

    const checkAuth = () => {
        const storedToken = localStorage.getItem('token')
        const storedUser = localStorage.getItem('user')

        if (storedToken && storedUser) {
            token.value = storedToken
            user.value = JSON.parse(storedUser)
        }
    }

    return {
        user: computed(() => user.value),
        token: computed(() => token.value),
        isLoggedIn,
        login,
        logout,
        updateUser,
        checkAuth
    }
} 