import type {
    ApiClient,
    DalkotListResponse,
    DalkotMasterData,
    DalkotMonthlySPJRecapResponse,
    DalkotPeriodParams,
    DalkotRecapParams,
    DalkotRecapResponse,
    DalkotRecord,
    TravelRecord,
    User
} from './types';

// Hardcode BASE_URL to always use the proxy to prevent any CORS or Direct-Backend 0 byte body issues
const BASE_URL = '/api/v1';

export class RealApiClient implements ApiClient {
    private token: string | null = null;
    private unauthorizedHandler: ((reason?: string) => void) | null = null;

    constructor() {
        if (typeof window !== 'undefined') {
            this.token = localStorage.getItem('auth_token');
        }
    }

    setUnauthorizedHandler(handler: (reason?: string) => void) {
        this.unauthorizedHandler = handler;
    }

    private async request<T>(endpoint: string, options: RequestInit = {}, customFetch?: typeof fetch): Promise<T> {
        const headers: HeadersInit = {
            'Content-Type': 'application/json',
            ...(this.token ? { 'Authorization': `Bearer ${this.token}` } : {})
        };

        const fetcher = customFetch || (typeof window !== 'undefined' ? window.fetch : fetch);
        const response = await fetcher(`${BASE_URL}${endpoint}`, {
            ...options,
            headers: {
                ...headers,
                ...options.headers
            }
        });

        if (response.status === 204) {
            return null as unknown as T;
        }

        if (!response.ok) {
            const errorText = await response.text();
            let errorMessage = `API Error: ${response.status}`;
            try {
                const errorJson = JSON.parse(errorText);
                if (errorJson.message) errorMessage = errorJson.message;
            } catch (e) {
                // ignore
            }

            if (response.status === 401) {
                if (this.unauthorizedHandler && endpoint !== '/auth/login') {
                    this.unauthorizedHandler(errorMessage);
                }
                throw new Error(errorMessage);
            }
            
            throw new Error(errorMessage);
        }

        return response.json();
    }

    private async multipartRequest<T>(
        endpoint: string,
        method: 'POST' | 'PUT',
        formData: FormData
    ): Promise<T> {
        const headers: HeadersInit = {
            ...(this.token
                ? {
                      Authorization: `Bearer ${this.token}`
                  }
                : {})
        };

        const response = await fetch(
            `${BASE_URL}${endpoint}`,
            {
                method,
                headers,
                body: formData
            }
        );

        if (response.status === 204) {
            return null as T;
        }

        if (!response.ok) {
            const errorText = await response.text();

            let errorMessage =
                `API Error: ${response.status}`;

            try {
                const errorJson = JSON.parse(errorText);

                if (errorJson.message) {
                    errorMessage = errorJson.message;
                }
            } catch {
                if (errorText) {
                    errorMessage = errorText;
                }
            }

            if (errorMessage.toLowerCase() === 'invalid credentials') {
                errorMessage = 'Username atau password yang Anda masukkan tidak sesuai.';
            }

            if (
                response.status === 401 &&
                endpoint !== '/auth/login' &&
                this.unauthorizedHandler
            ) {
                this.unauthorizedHandler(
                    errorMessage
                );
            }

            throw new Error(errorMessage);
        }

        return response.json();
    }

    // --- Auth ---
    async login(email: string, password?: string): Promise<{ user: User; token?: string; require_password_change?: boolean }> {
        const res = await this.request<{ user: User; token: string; require_password_change: boolean }>('/auth/login', {
            method: 'POST',
            body: JSON.stringify({ email, password })
        });
        
        this.token = res.token;
        if (typeof window !== 'undefined') localStorage.setItem('auth_token', res.token);
        
        return res;
    }

    async register(email: string, password: string, name: string, role?: string): Promise<User> {
        return this.request<User>('/auth/register', {
            method: 'POST',
            body: JSON.stringify({ email, password, name, role })
        });
    }

    async logout(): Promise<void> {
        this.token = null;
        if (typeof window !== 'undefined') localStorage.removeItem('auth_token');
        // Optional: Call backend logout endpoint if it exists
    }

    async getCurrentUser(): Promise<User | null> {
        if (!this.token) return null;
        try {
            return await this.request<User>('/auth/me');
        } catch (e) {
            return null;
        }
    }

    async changePassword(newPassword: string): Promise<void> {
        return this.request<void>('/auth/change-password', {
            method: 'PUT',
            body: JSON.stringify({ new_password: newPassword })
        });
    }

    // --- User Management ---

    async getUsers(filters?: { role?: string; search?: string }): Promise<User[]> {
        let query = '';
        if (filters) {
            const params = new URLSearchParams();
            if (filters.role) params.append('role', filters.role);
            if (filters.search) params.append('search', filters.search);
            query = '?' + params.toString();
        }
        return this.request<User[]>(`/users${query}`);
    }

    async getNextTelegramId(): Promise<{ nextTelegramId: string }> {
        return this.request<{ nextTelegramId: string }>('/users/next-telegram-id');
    }

    async createUser(user: Omit<User, 'id'>): Promise<User> {
        return this.request<User>('/users', {
            method: 'POST',
            body: JSON.stringify(user)
        });
    }

    async updateUser(id: string | number, user: Partial<User>): Promise<User> {
        return this.request<User>(`/users/${id}`, {
            method: 'PUT',
            body: JSON.stringify(user)
        });
    }

    async deleteUser(id: string | number): Promise<void> {
        return this.request<void>(`/users/${id}`, {
            method: 'DELETE'
        });
    }

    // --- Files ---
    async uploadFile(file: File): Promise<{path: string}> {
        const formData = new FormData();
        const filename = file.name || 'uploaded_file.pdf';
        formData.append('file', file, filename);

        const headers: HeadersInit = {
            ...(this.token ? { 'Authorization': `Bearer ${this.token}` } : {})
        };

        const response = await fetch(`${BASE_URL}/upload`, {
            method: 'POST',
            headers,
            body: formData
        });

        if (!response.ok) {
            if (response.status === 401 && this.unauthorizedHandler) {
                this.unauthorizedHandler();
            }
            const errText = await response.text().catch(() => '');
            let errMsg = `Upload failed (${response.status}): ${response.statusText || 'Gagal mengunggah berkas'}`;
            try {
                const parsed = JSON.parse(errText);
                if (parsed.message || parsed.error) {
                    errMsg = parsed.message || parsed.error;
                }
            } catch {
                if (errText) errMsg = errText;
            }
            throw new Error(errMsg);
        }

        return response.json();
    }

    // --- Records ---
    async getDashboardSummary(customFetch?: typeof fetch): Promise<import('./types').DashboardSummary> {
        return this.request<import('./types').DashboardSummary>('/dashboard/summary', {}, customFetch);
    }

    async getAgendaPimpinan(filters?: { stakeholder?: string; month?: number; year?: number }): Promise<import('./types').AgendaPimpinanResponse> {
        const cleanFilters: Record<string, string> = {};
        if (filters?.stakeholder) cleanFilters.stakeholder = filters.stakeholder;
        if (filters?.month) cleanFilters.month = String(filters.month);
        if (filters?.year) cleanFilters.year = String(filters.year);
        const query = Object.keys(cleanFilters).length > 0 ? '?' + new URLSearchParams(cleanFilters).toString() : '';
        return this.request<import('./types').AgendaPimpinanResponse>(`/agenda-pimpinan${query}`);
    }

    async getRecords(filters?: Record<string, any>): Promise<TravelRecord[]> {
        const query = filters ? '?' + new URLSearchParams(filters).toString() : '';
        return this.request<TravelRecord[]>(`/records${query}`);
    }

    async getPaginatedRecords(params: import('./types').PaginatedParams, customFetch?: typeof fetch): Promise<import('./types').PaginatedResponse> {
        // Remove undefined values
        const cleanParams = Object.fromEntries(Object.entries(params).filter(([_, v]) => v !== undefined && v !== ''));
        const query = new URLSearchParams(cleanParams as any).toString();
        return this.request<import('./types').PaginatedResponse>(`/records/paginated?${query}`, {}, customFetch);
    }

    async getRecordById(id: string): Promise<TravelRecord | null> {
        return this.request<TravelRecord>(`/records/${id}`);
    }

    private async fetchDocument(id: string, type: string, format: 'pdf' | 'docx' = 'pdf', templateFormat?: string): Promise<Blob> {
        const headers: HeadersInit = {
            ...(this.token ? { 'Authorization': `Bearer ${this.token}` } : {})
        };

        const formatPath = format === 'pdf' ? 'stream' : 'docx';
        let url = `${BASE_URL}/records/${id}/${type}-${formatPath}`;
        if (templateFormat) {
            url += `?format=${encodeURIComponent(templateFormat)}`;
        }
        const response = await fetch(url, {
            method: 'GET',
            headers
        });


        if (!response.ok) {
            if (response.status === 401 && this.unauthorizedHandler) {
                this.unauthorizedHandler();
            }
            const errorText = await response.text();
            let errorMessage = response.statusText;
            try {
                const errorJson = JSON.parse(errorText);
                if (errorJson.message) errorMessage = errorJson.message;
            } catch (e) {
                if (errorText) errorMessage = errorText;
            }
            throw new Error(`Export ${type.toUpperCase()} ${format.toUpperCase()} failed: ${errorMessage}`);
        }

        const buffer = await response.arrayBuffer();
        if (buffer.byteLength === 0) {
            throw new Error(`Data dokumen ${format.toUpperCase()} kosong (0 byte) diterima dari server untuk tipe ${type}.`);
        }
        
        const mimeType = format === 'pdf' 
            ? 'application/pdf' 
            : 'application/vnd.openxmlformats-officedocument.wordprocessingml.document';
            
        return new Blob([buffer], { type: mimeType });
    }

    async exportSpdPdf(id: string): Promise<Blob> {
        return this.fetchDocument(id, 'spd', 'pdf');
    }

    async exportSpdDocx(id: string): Promise<Blob> {
        return this.fetchDocument(id, 'spd', 'docx');
    }

    async exportLaporanPdf(id: string, templateFormat?: string): Promise<Blob> {
        return this.fetchDocument(id, 'laporan', 'pdf', templateFormat);
    }

    async exportLaporanDocx(id: string, templateFormat?: string): Promise<Blob> {
        return this.fetchDocument(id, 'laporan', 'docx', templateFormat);
    }

    async exportRincianPdf(id: string): Promise<Blob> {
        return this.fetchDocument(id, 'rincian', 'pdf');
    }

    async exportRincianDocx(id: string): Promise<Blob> {
        return this.fetchDocument(id, 'rincian', 'docx');
    }

    async createRecord(record: any): Promise<TravelRecord[]> {
         const employees = record.employees || [record.employee];
         const createdRecords: TravelRecord[] = [];

         const safeDate = (d: any) => {
             if (!d) return undefined;
             const date = new Date(d);
             return isNaN(date.getTime()) ? undefined : date.toISOString();
         };

         // Map locations to have ISO dates
         const locations = (record.locations || []).map((loc: any) => ({
             ...loc,
             startDate: safeDate(loc.startDate),
             endDate: safeDate(loc.endDate)
         }));

         const employeeIds = employees.map((e: any) => e.id);
         const suratTugasGroups = Array.isArray(record.suratTugasGroups)
             ? record.suratTugasGroups.map((g: any) => ({
                   ...g,
                   suratTugasDate: safeDate(g?.suratTugasDate)
               }))
             : undefined;
         const payload = {
             ...record,
             employeeIds: employeeIds,
             employee: undefined,
             employees: undefined,
             startDate: safeDate(record.startDate),
             endDate: safeDate(record.endDate),
             suratTugasDate: safeDate(record.suratTugasDate),
             ...(suratTugasGroups ? { suratTugasGroups } : {}),
             locations: locations
         };

         // The backend CreateRecordsBulk now returns the created records.
         try {
             const res = await this.request<TravelRecord[]>('/records', {
                 method: 'POST',
                 body: JSON.stringify(payload)
             });
             
             // Attach employee data manually from the original selection so the UI has all info immediately
             if (Array.isArray(res)) {
                 return res.map(r => {
                     const emp = employees.find((e: any) => e.id === r.employeeId);
                     return { ...r, employee: emp };
                 });
             }
             return res ? [res as TravelRecord] : [];
         } catch (e: any) {
             throw e;
         }
    }
    async updateRecord(id: string, record: Partial<TravelRecord>): Promise<TravelRecord> {
        const safeDate = (d: any) => {
            if (!d) return undefined;
            const date = new Date(d);
            return isNaN(date.getTime()) ? undefined : date.toISOString();
        };

        const payload: any = {
            ...record,
        };
        if (record.startDate !== undefined) payload.startDate = safeDate(record.startDate);
        if (record.endDate !== undefined) payload.endDate = safeDate(record.endDate);
        if (record.suratTugasDate !== undefined) payload.suratTugasDate = safeDate(record.suratTugasDate);
        if (
            payload.financeSourceId === '' ||
            payload.financeSourceId === '00000000-0000-0000-0000-000000000000'
        ) {
            payload.financeSourceId = undefined;
        }
        if (record.locations !== undefined) {
            payload.locations = record.locations.map((loc: any) => ({
                ...loc,
                startDate: safeDate(loc.startDate),
                endDate: safeDate(loc.endDate)
            }));
        }

        return this.request<TravelRecord>(`/records/${id}`, {
            method: 'PUT',
            body: JSON.stringify(payload)
        });
    }

    deleteRecord(id: string): Promise<void> {
        return this.request<void>(`/records/${id}`, {
            method: 'DELETE'
        });
    }

    deleteRecordsBySpd(spd: string): Promise<void> {
        return this.request<void>(`/records/spd/${spd}`, {
            method: 'DELETE'
        });
    }

    async importExcel(file: File): Promise<import('./types').ImportResult> {
        const formData = new FormData();
        formData.append('file', file);

        const headers: HeadersInit = {
            ...(this.token ? { 'Authorization': `Bearer ${this.token}` } : {})
        };

        const response = await fetch(`${BASE_URL}/records/import`, {
            method: 'POST',
            headers,
            body: formData
        });

        if (!response.ok) {
            if (response.status === 401 && this.unauthorizedHandler) {
                this.unauthorizedHandler();
            }
            const errorText = await response.text();
            let errorMessage = `Import gagal: ${response.status}`;
            try {
                const errorJson = JSON.parse(errorText);
                if (errorJson.message) errorMessage = errorJson.message;
            } catch (e) { /* ignore */ }
            throw new Error(errorMessage);
        }

        return response.json();
    }

    // Master Data
    getProvinces(): Promise<any[]> {
        return this.request<any[]>('/master/provinces');
    }

    getSBMRates(): Promise<any[]> {
        return this.request<any[]>('/master/sbm-rates');
    }

    getSettings(): Promise<any> {
        return this.request<any>('/master/settings');
    }

    updateSettings(settings: any): Promise<void> {
        return this.request<void>('/master/settings', {
            method: 'PUT',
            body: JSON.stringify(settings)
        });
    }

    // GUP

async getGupTransactions(): Promise<
    import('./types').GupTransaction[]
> {
    return this.request<
        import('./types').GupTransaction[]
    >('/gup');
}

async getGupTransactionById(
    id: string
): Promise<import('./types').GupTransaction> {
    return this.request<
        import('./types').GupTransaction
    >(`/gup/${encodeURIComponent(id)}`);
}

async getGupMaster(
    year: number = new Date().getFullYear()
): Promise<import('./types').GupMasterData> {
    return this.request<
        import('./types').GupMasterData
    >(`/gup/master?year=${encodeURIComponent(year)}`);
}

async createGupProcurementType(payload: {
    name: string;
    accountCodeId?: string;
    accountCode?: string;
    mak?: string;
}): Promise<import('./types').GupProcurementType> {
    return this.request<import('./types').GupProcurementType>(
        '/gup/procurement-types',
        {
            method: 'POST',
            body: JSON.stringify(payload)
        }
    );
}

async updateGupProcurementType(
    id: string,
    payload: {
        name: string;
        accountCodeId?: string;
        accountCode?: string;
        mak?: string;
    }
): Promise<import('./types').GupProcurementType> {
    return this.request<import('./types').GupProcurementType>(
        `/gup/procurement-types/${encodeURIComponent(id)}`,
        {
            method: 'PUT',
            body: JSON.stringify(payload)
        }
    );
}

async deleteGupProcurementType(id: string): Promise<void> {
    await this.request<{ message: string }>(
        `/gup/procurement-types/${encodeURIComponent(id)}`,
        { method: 'DELETE' }
    );
}

async createGup(
    formData: FormData
): Promise<import('./types').GupTransaction> {
    return this.multipartRequest<
        import('./types').GupTransaction
    >(
        '/gup',
        'POST',
        formData
    );
}

async updateGup(
    id: string,
    formData: FormData
): Promise<import('./types').GupTransaction> {
    return this.multipartRequest<
        import('./types').GupTransaction
    >(
        `/gup/${encodeURIComponent(id)}`,
        'PUT',
        formData
    );
}

async deleteGup(
    id: string
): Promise<void> {
    await this.request<{ message: string }>(
        `/gup/${encodeURIComponent(id)}`,
        {
            method: 'DELETE'
        }
    );
}

async getGupReport(
    year: number = new Date().getFullYear()
): Promise<any> {
    return this.request<any>(
        `/gup-report?year=${encodeURIComponent(
            String(year)
        )}`
    );
}

async updateGupReportBudget(payload: {
    year: number;
    procurementTypeId: string;
    amount: number;
}): Promise<any> {
    return this.request<any>(
        '/gup-report/budget',
        {
            method: 'PUT',
            body: JSON.stringify(payload)
        }
    );
}

async getGupLs(
    year: number = new Date().getFullYear()
): Promise<any> {
    return this.request<any>(
        `/gup-ls?year=${encodeURIComponent(String(year))}`
    );
}

async updateGupLs(payload: {
    year: number;
    fundingSourceId: string;
    amount: number;
}): Promise<any> {
    return this.request<any>(
        '/gup-ls',
        {
            method: 'PUT',
            body: JSON.stringify(payload)
        }
    );
}

async getFinanceSources(
    year: number = new Date().getFullYear()
): Promise<import('./types').FinanceDashboard> {
    return this.request<import('./types').FinanceDashboard>(
        `/finance-sources?year=${encodeURIComponent(String(year))}`
    );
}

async getFinanceSourceOptions(
    year: number,
    budgetType: 'GUP' | 'LS',
    spdNumber: string = ''
): Promise<import('./types').FinanceSourceOption[]> {
    const params = new URLSearchParams();
    params.set('year', String(year));
    params.set('budgetType', budgetType);
    if (spdNumber) {
        params.set('spdNumber', spdNumber);
    }

    return this.request<import('./types').FinanceSourceOption[]>(
        `/finance-sources/options?${params.toString()}`
    );
}

async createFinanceSource(
    payload: import('./types').SaveFinanceSourcePayload
): Promise<import('./types').FinanceSource> {
    return this.request<import('./types').FinanceSource>(
        '/finance-sources',
        {
            method: 'POST',
            body: JSON.stringify(payload)
        }
    );
}

async updateFinanceSource(
    id: string,
    payload: import('./types').SaveFinanceSourcePayload
): Promise<import('./types').FinanceSource> {
    return this.request<import('./types').FinanceSource>(
        `/finance-sources/${encodeURIComponent(id)}`,
        {
            method: 'PUT',
            body: JSON.stringify(payload)
        }
    );
}

async deleteFinanceSource(id: string): Promise<void> {
    await this.request<{ message: string }>(
        `/finance-sources/${encodeURIComponent(id)}`,
        { method: 'DELETE' }
    );
}

async createFinanceAllocation(
    payload: import('./types').SaveFinanceAllocationPayload
): Promise<import('./types').FinanceAllocation> {
    return this.request<import('./types').FinanceAllocation>(
        '/finance-sources/allocations',
        {
            method: 'POST',
            body: JSON.stringify(payload)
        }
    );
}

async deleteFinanceAllocation(id: string): Promise<void> {
    await this.request<{ message: string }>(
        `/finance-sources/allocations/${encodeURIComponent(id)}`,
        { method: 'DELETE' }
    );
}

    // --- Dalkot ---

    async getDalkotMaster(): Promise<DalkotMasterData> {
        return this.request<DalkotMasterData>(
            '/dalkot/master'
        );
    }

    async getDalkotList(): Promise<DalkotListResponse> {
        return this.request<DalkotListResponse>(
            '/dalkot'
        );
    }

    async getDalkotRecap(
        params: DalkotRecapParams
    ): Promise<DalkotRecapResponse> {
        const query = new URLSearchParams({
            month: String(params.month),
            year: String(params.year)
        });
        if (params.officerId) {
            query.set('officerId', params.officerId);
        }
        return this.request<DalkotRecapResponse>(
            `/dalkot/recap?${query.toString()}`
        );
    }

    async getDalkotMonthlySPJRecap(
        params: DalkotPeriodParams
    ): Promise<DalkotMonthlySPJRecapResponse> {
        const query = new URLSearchParams({
            month: String(params.month),
            year: String(params.year)
        });
        return this.request<DalkotMonthlySPJRecapResponse>(
            `/dalkot/recap/monthly-spj?${query.toString()}`
        );
    }

    async getDalkotById(
        id: string
    ): Promise<DalkotRecord> {
        return this.request<DalkotRecord>(
            `/dalkot/${encodeURIComponent(id)}`
        );
    }

    async createDalkot(
        formData: FormData
    ): Promise<DalkotRecord> {
        return this.multipartRequest<DalkotRecord>(
            '/dalkot',
            'POST',
            formData
        );
    }

    async updateDalkot(
        id: string,
        formData: FormData
    ): Promise<DalkotRecord> {
        return this.multipartRequest<DalkotRecord>(
            `/dalkot/${encodeURIComponent(id)}`,
            'PUT',
            formData
        );
    }

    async verifyDalkot(
        id: string,
        payload: import('./types').DalkotVerifyPayload
    ): Promise<DalkotRecord> {
        return this.request<DalkotRecord>(
            `/dalkot/${encodeURIComponent(id)}/verify`,
            {
                method: 'PUT',
                body: JSON.stringify(payload)
            }
        );
    }

    async deleteDalkot(
        id: string
    ): Promise<void> {
        await this.request<{ message: string }>(
            `/dalkot/${encodeURIComponent(id)}`,
            {
                method: 'DELETE'
            }
        );
    }

    // --- Chatbot Financial Analytics ---

    private chatbotQuery(params?: { year?: number; month?: number }): string {
        const query = new URLSearchParams();
        if (params?.year) query.set('year', String(params.year));
        if (params?.month) query.set('month', String(params.month));
        const value = query.toString();
        return value ? `?${value}` : '';
    }

    async getChatbotGup(
        params?: { year?: number; month?: number }
    ): Promise<import('./types').ChatbotGupAnalysis> {
        return this.request<import('./types').ChatbotGupAnalysis>(
            `/chatbot/gup${this.chatbotQuery(params)}`
        );
    }

    async getChatbotOutsideCity(
        params?: { year?: number; month?: number }
    ): Promise<import('./types').ChatbotOutsideCityAnalysis> {
        return this.request<import('./types').ChatbotOutsideCityAnalysis>(
            `/chatbot/luar-kota${this.chatbotQuery(params)}`
        );
    }

    async getChatbotInsideCity(
        params?: { year?: number; month?: number }
    ): Promise<import('./types').ChatbotInsideCityAnalysis> {
        return this.request<import('./types').ChatbotInsideCityAnalysis>(
            `/chatbot/dalam-kota${this.chatbotQuery(params)}`
        );
    }

    async createTelegramLinkCode(): Promise<{ code: string; expiresInSeconds: number; instruction: string }> {
        return this.request('/telegram/link-code', { method: 'POST' });
    }

    async getTelegramAdminAccounts(): Promise<import('./types').TelegramAdminAccount[]> {
        return this.request('/telegram/admin/accounts');
    }

    async getTelegramPendingReports(): Promise<import('./types').TelegramPendingReport[]> {
        return this.request('/telegram/admin/pending-reports');
    }

    async createTelegramActivationCode(userId: string): Promise<import('./types').TelegramActivationResult> {
        return this.request('/telegram/admin/activation-codes', {
            method: 'POST',
            body: JSON.stringify({ userId })
        });
    }

    async sendTelegramReminder(recordId: string): Promise<{ ok: boolean; message: string; recordId: string }> {
        return this.request('/telegram/admin/reminders', {
            method: 'POST',
            body: JSON.stringify({ recordId })
        });
    }

    async sendChatbotMessage(message: string): Promise<import('./types').ChatbotMessageResponse> {
        return this.request<import('./types').ChatbotMessageResponse>('/chatbot/message', {
            method: 'POST',
            body: JSON.stringify({ message })
        });
    }

    async getPimpinan(): Promise<import('./types').Pimpinan[]> {
        return this.request<import('./types').Pimpinan[]>('/pimpinan');
    }

    async getPimpinanById(id: string): Promise<import('./types').Pimpinan> {
        return this.request<import('./types').Pimpinan>(`/pimpinan/${encodeURIComponent(id)}`);
    }

    async createPimpinan(data: import('./types').CreatePimpinanRequest): Promise<import('./types').Pimpinan> {
        return this.request<import('./types').Pimpinan>('/pimpinan', {
            method: 'POST',
            body: JSON.stringify(data)
        });
    }

    async updatePimpinan(id: string, data: import('./types').UpdatePimpinanRequest): Promise<import('./types').Pimpinan> {
        return this.request<import('./types').Pimpinan>(`/pimpinan/${encodeURIComponent(id)}`, {
            method: 'PUT',
            body: JSON.stringify(data)
        });
    }

    async deletePimpinan(id: string): Promise<void> {
        return this.request<void>(`/pimpinan/${encodeURIComponent(id)}`, {
            method: 'DELETE'
        });
    }

    async addPendamping(pimpinanId: string, data: { nama: string; jabatan?: string; nip?: string }): Promise<import('./types').PendampingItem> {
        return this.request<import('./types').PendampingItem>(`/pimpinan/${encodeURIComponent(pimpinanId)}/pendamping`, {
            method: 'POST',
            body: JSON.stringify(data)
        });
    }

    async deletePendamping(pimpinanId: string, pendampingId: string): Promise<void> {
        return this.request<void>(`/pimpinan/${encodeURIComponent(pimpinanId)}/pendamping/${encodeURIComponent(pendampingId)}`, {
            method: 'DELETE'
        });
    }

    async getNotifications(): Promise<{ notifications: any[]; unreadCount: number }> {
        return this.request<{ notifications: any[]; unreadCount: number }>('/notifications');
    }

    async markNotificationRead(id: string): Promise<void> {
        await this.request<void>(`/notifications/${encodeURIComponent(id)}/read`, {
            method: 'PUT'
        });
    }

    async markAllNotificationsRead(): Promise<void> {
        await this.request<void>('/notifications/read-all', {
            method: 'PUT'
        });
    }

    async sendReportReminder(recordId: string, message = ''): Promise<{ message: string; notification: any }> {
        return this.request<{ message: string; notification: any }>('/notifications/remind-report', {
            method: 'POST',
            body: JSON.stringify({ recordId, message })
        });
    }

    async getVapidPublicKey(): Promise<{ publicKey: string }> {
        return this.request<{ publicKey: string }>('/notifications/push/vapid-public-key');
    }

    async subscribePush(subscription: {
        endpoint: string;
        keys: { p256dh: string; auth: string };
    }): Promise<{ message: string }> {
        return this.request<{ message: string }>('/notifications/push/subscribe', {
            method: 'POST',
            body: JSON.stringify(subscription)
        });
    }

    async unsubscribePush(endpoint = ''): Promise<{ message: string }> {
        return this.request<{ message: string }>('/notifications/push/unsubscribe', {
            method: 'POST',
            body: JSON.stringify({ endpoint })
        });
    }

    async sendTestPush(): Promise<{ message: string; sent: number }> {
        return this.request<{ message: string; sent: number }>('/notifications/push/test', {
            method: 'POST'
        });
    }

    async updateMyProfile(data: {
        name: string;
        email?: string;
        nip?: string;
        nomorHp?: string;
        pangkat?: string;
        golongan?: string;
        jabatan?: string;
    }): Promise<User> {
        return this.request<User>('/auth/me', {
            method: 'PUT',
            body: JSON.stringify(data)
        });
    }

    async getFinanceReport(params: import('./types').FinanceReportFilter = {}): Promise<import('./types').FinanceReportResponse> {
        const qs = new URLSearchParams();
        if (params.month) qs.set('month', String(params.month));
        if (params.year) qs.set('year', String(params.year));
        if (params.financeSourceId) qs.set('finance_source_id', params.financeSourceId);
        if (params.status && params.status !== 'all') qs.set('status', params.status);
        if (params.search?.trim()) qs.set('search', params.search.trim());
        const suffix = qs.toString() ? `?${qs.toString()}` : '';
        return this.request<import('./types').FinanceReportResponse>(`/finance-report${suffix}`);
    }

    async updateFinanceReportMeta(
        recordId: string,
        payload: import('./types').FinanceReportMetaPayload
    ): Promise<{ message: string }> {
        return this.request<{ message: string }>(`/finance-report/${encodeURIComponent(recordId)}/meta`, {
            method: 'PUT',
            body: JSON.stringify(payload)
        });
    }

    async exportFinanceReportExcel(
        params: import('./types').FinanceReportExportOptions = {}
    ): Promise<{ blob: Blob; filename: string }> {
        const qs = new URLSearchParams();
        if (params.layout) qs.set('layout', params.layout);
        if (params.month) qs.set('month', String(params.month));
        if (params.year) qs.set('year', String(params.year));
        if (params.financeSourceId) qs.set('finance_source_id', params.financeSourceId);
        if (params.status && params.status !== 'all') qs.set('status', params.status);
        if (params.search?.trim()) qs.set('search', params.search.trim());
        if (params.satker?.trim()) qs.set('satker', params.satker.trim());
        if (params.kodeSatker?.trim()) qs.set('kode_satker', params.kodeSatker.trim());

        const headers: HeadersInit = {
            ...(this.token ? { Authorization: `Bearer ${this.token}` } : {})
        };
        const suffix = qs.toString() ? `?${qs.toString()}` : '';
        const response = await fetch(`${BASE_URL}/finance-report/export${suffix}`, { headers });

        if (!response.ok) {
            const text = await response.text();
            let message = `Gagal mengunduh file Excel (${response.status})`;
            try {
                const parsed = JSON.parse(text);
                if (parsed.message) message = parsed.message;
            } catch {
                // ignore
            }
            throw new Error(message);
        }

        const disposition = response.headers.get('Content-Disposition') || '';
        const match = disposition.match(/filename="?([^"]+)"?/i);
        const filename = match?.[1] || `Laporan_Keuangan_Perjadin_${params.layout === 'split' ? '2Sheet' : '1Sheet'}.xlsx`;
        const blob = await response.blob();
        return { blob, filename };
    }
}
