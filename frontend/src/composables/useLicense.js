import { ref } from 'vue'
import { GetLicenseStatus, ImportLicense, RemoveLicense } from '@wailsjs/go/main/App'

const licenseStatus = ref({
    state: 'trial',
    canUse: true,
    trialDaysLeft: 14,
    machineId: '',
    customer: '',
    licenseId: '',
    expireAt: '',
    isPermanent: false,
    tier: '',
    message: '正在获取授权状态...'
})

const licenseLoading = ref(false)
const licenseModalOpen = ref(false)

export function useLicense() {
    async function loadLicenseStatus() {
        licenseLoading.value = true
        try {
            if (window?.go?.main?.App?.GetLicenseStatus) {
                const res = await GetLicenseStatus()
                if (res) {
                    licenseStatus.value = res
                }
            } else {
                // 浏览器调试模式模拟数据
                licenseStatus.value = {
                    state: 'trial',
                    canUse: true,
                    trialDaysLeft: 14,
                    machineId: 'TBX-DEV8-MOCK-TEST-2026',
                    customer: '',
                    licenseId: '',
                    expireAt: '',
                    isPermanent: false,
                    tier: 'Trial',
                    message: '开发预览环境（模拟 14 天试用）'
                }
            }
        } catch (e) {
            console.error('获取许可证状态失败:', e)
        } finally {
            licenseLoading.value = false
        }
    }

    async function applyLicense(content) {
        licenseLoading.value = true
        try {
            if (window?.go?.main?.App?.ImportLicense) {
                const res = await ImportLicense(content)
                licenseStatus.value = res
                return { success: true, status: res }
            } else {
                // 浏览器调试模式模拟激活
                licenseStatus.value = {
                    state: 'licensed',
                    canUse: true,
                    trialDaysLeft: 0,
                    machineId: 'TBX-DEV8-MOCK-TEST-2026',
                    customer: '本地开发测试授权',
                    licenseId: 'LIC-2026-DEV',
                    expireAt: '2027-10-09',
                    isPermanent: false,
                    tier: 'Standard',
                    message: '开发模式模拟激活成功'
                }
                return { success: true, status: licenseStatus.value }
            }
        } catch (e) {
            return { success: false, error: e?.message || String(e) }
        } finally {
            licenseLoading.value = false
        }
    }

    async function revokeLicense() {
        licenseLoading.value = true
        try {
            if (window?.go?.main?.App?.RemoveLicense) {
                const res = await RemoveLicense()
                licenseStatus.value = res
                return { success: true, status: res }
            } else {
                licenseStatus.value = {
                    state: 'trial',
                    canUse: true,
                    trialDaysLeft: 14,
                    machineId: 'TBX-DEV8-MOCK-TEST-2026',
                    customer: '',
                    licenseId: '',
                    expireAt: '',
                    isPermanent: false,
                    tier: 'Trial',
                    message: '已恢复试用状态'
                }
                return { success: true, status: licenseStatus.value }
            }
        } catch (e) {
            return { success: false, error: e?.message || String(e) }
        } finally {
            licenseLoading.value = false
        }
    }

    return {
        licenseStatus,
        licenseLoading,
        licenseModalOpen,
        loadLicenseStatus,
        applyLicense,
        revokeLicense,
    }
}
