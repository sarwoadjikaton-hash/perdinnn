<script>
	function getDisplayName(name) {
		if (!name) return '';
		const parts = name.split('/');
		const cleanName = parts[parts.length - 1];
		if (cleanName.length > 36 && cleanName.includes('_')) {
			const splitName = cleanName.split('_');
			if (splitName[0].length === 36 || splitName[0].length === 32) {
				return 'Surat_Tugas_' + splitName.slice(1).join('_');
			}
		}
		return cleanName;
	}
	import { page } from '$app/stores';
	import {
		recordsStore,
		addRecord,
		updateRecord,
		deleteRecord,
		loadRecords,
		updateMultipleRecords,
		isFetchingRecords,
		clearStores
	} from '$lib/features/pengajuan/store';
	import { userStore } from '$lib/features/auth/store';
	import { loadingStore, startLoading, stopLoading } from '$lib/shared/stores/loading';
	import {
		provincesStore,
		isPimpinanRecord,
		inferUangRepresentasi,
		isTeamOperatorAccount,
		extractPimpinanName,
		findPimpinanOfficer
	} from '$lib/shared/stores/master-data';
	import {
		findLuarNegeriRate,
		inferLuarNegeriGolongan,
		fetchCurrentUsdToIdrRate,
		getEffectiveUsdToIdrRate
	} from '$lib/shared/stores/sbm-luar-negeri';
	import { toast } from '$lib/shared/stores/toast';
	import { api } from '$lib/shared/api';
	import { onMount } from 'svelte';
	import { goto, invalidateAll } from '$app/navigation';
	import {
		getInitials,
		toTitleCase,
		formatCurrency,
		compressImage,
		getBlobUrl,
		generateThumbnailUrl,
		formatSuratTugasKemnaker,
		getTripChecklist,
		calculateMultiLocationBreakdown,
		findProvinceRate
	} from '$lib/shared/utils/utils';
	import { fade } from 'svelte/transition';
	import { cn } from '$lib/shared/utils/utils';

	// UI
	import Button from '$lib/shared/ui/button/Button.svelte';
	import Label from '$lib/shared/ui/label/Label.svelte';
	import WordEditor from '$lib/shared/ui/rich-editor/WordEditor.svelte';
	import { countReportWords, extractPlainText } from '$lib/shared/ui/rich-editor/utils';
	import Input from '$lib/shared/ui/input/Input.svelte';
	import Select from '$lib/shared/ui/select/Select.svelte';
	import DocumentViewer from '$lib/shared/ui/document-viewer/DocumentViewer.svelte';
	import Dialog from '$lib/shared/ui/dialog/Dialog.svelte';
	import { ConfirmationModal } from '$lib/shared/ui/confirmation-modal';

	async function uploadAndGetPath(file) {
		if (!file) return null;
		startLoading('Mengupload file...');
		try {
			const res = await api.uploadFile(file);
			return res.path;
		} catch (err) {
			toast.error('Gagal mengupload file');
			return null;
		} finally {
			stopLoading();
		}
	}

	let spd = $page.params.spd || '';
	$: currentTab = $page.url.searchParams.get('tab') || 'laporan';

	$: allRecordsForSpd = spd
		? $recordsStore
				.filter((r) => r.spd === decodeURIComponent(spd))
				.sort((a, b) => (a.sequenceNumber || 0) - (b.sequenceNumber || 0))
		: [];
	$: pimpinanRecords = allRecordsForSpd.filter((r) => isPimpinanRecord(r));
	$: staffRecords = allRecordsForSpd.filter((r) => !isPimpinanRecord(r));
	$: hasSeparatePimpinan = pimpinanRecords.length > 0;
	$: stakeholderPimpinanName = extractPimpinanName(record?.stakeholder);
	$: hasStakeholderWithoutPimpinanRecord = Boolean(
		record && stakeholderPimpinanName && pimpinanRecords.length === 0
	);
	$: orderedRincianRecords = [...pimpinanRecords, ...staffRecords];

	let addingPimpinanRecord = false;
	let deletePimpinanTarget = null;
	let isDeletePimpinanOpen = false;
	let deletingPimpinan = false;

	function requestDeletePimpinan(pimRecord) {
		if (!pimRecord || !canEditEmployeeRincian(pimRecord)) return;
		deletePimpinanTarget = pimRecord;
		isDeletePimpinanOpen = true;
	}

	async function confirmDeletePimpinan() {
		if (!deletePimpinanTarget || deletingPimpinan) return;
		deletingPimpinan = true;
		startLoading();
		try {
			const targetId = deletePimpinanTarget.id;
			const targetName = deletePimpinanTarget.employee?.name || 'Pimpinan';
			await deleteRecord(targetId);
			if (localCosts[targetId]) {
				const nextCosts = { ...localCosts };
				delete nextCosts[targetId];
				localCosts = nextCosts;
			}
			if (financeMetaByRecord[targetId]) {
				const nextMeta = { ...financeMetaByRecord };
				delete nextMeta[targetId];
				financeMetaByRecord = nextMeta;
			}
			activeReportScope = 'staff';
			loadedForSpd = '';
			loadedReportScopeKey = '';
			sharedTextLoaded = false;
			sharedFilesLoaded = false;
			fullRecordFetchedFor = new Set();
			fullReportContentByRecord = {};
			empDocs = {};
			isDeletePimpinanOpen = false;
			deletePimpinanTarget = null;
			await loadRecords(spd);
			toast.success(`Rincian biaya & laporan ${targetName} berhasil dihapus.`);
		} catch (err) {
			toast.error(err?.message || 'Gagal menghapus rincian biaya Pimpinan.');
		} finally {
			deletingPimpinan = false;
			stopLoading();
		}
	}
	async function attachPimpinanRecordToSpd() {
		if (!record || !stakeholderPimpinanName || addingPimpinanRecord) return;
		addingPimpinanRecord = true;
		startLoading();
		try {
			const allUsers = await api.getUsers();
			const pimUser = findPimpinanOfficer(record.stakeholder, allUsers || []);
			if (!pimUser) {
				toast.error(`Akun Pimpinan "${stakeholderPimpinanName}" tidak ditemukan di Manajemen Pengguna.`);
				return;
			}
			const locs = getLocations(record);
			const isLuarNegeri = (record.type || '').toLowerCase() === 'luar_negeri';
			const totalDays = Math.max(1, getTotalDays(record));
			let dailyRateIdr = 0;
			let sbmTotal = 0;
			if (isLuarNegeri) {
				const countryInfo = findLuarNegeriRate(record.province || locs[0]?.province || '');
				const gol = inferLuarNegeriGolongan(pimUser);
				if (countryInfo) {
					dailyRateIdr = Math.round(countryInfo.rates[gol] * getEffectiveUsdToIdrRate());
					sbmTotal = dailyRateIdr * totalDays;
				} else {
					sbmTotal = Number(record.totalCost || 0);
					dailyRateIdr = Math.round(sbmTotal / totalDays);
				}
			} else {
				sbmTotal = calculateMultiLocationBreakdown(locs, $provincesStore).totalSbm;
				dailyRateIdr = Math.round(sbmTotal / totalDays);
			}
			const rep = isLuarNegeri ? null : inferUangRepresentasi(pimUser, 'luar_kota');
			const repTotal = rep && totalDays > 0 ? rep.rate * totalDays : 0;

			const created = await addRecord({
				spd: record.spd,
				email: $userStore.email,
				startDate: record.startDate,
				endDate: record.endDate,
				suratTugasPath: record.suratTugasPath || null,
				suratTugasNumber: record.suratTugasNumber || '',
				suratTugasDate: record.suratTugasDate || undefined,
				locations: locs,
				location: record.location,
				province: record.province,
				purpose: record.purpose,
				stakeholder: record.stakeholder,
				agenda: record.agenda,
				employees: [pimUser],
				type: record.type || 'luar_kota',
				totalCost: sbmTotal + repTotal,
				...(isLuarNegeri
					? {
							costs: {
								transportMode: 'pesawat',
								dailyAllowanceDays: totalDays,
								dailyAllowanceRate: dailyRateIdr,
								ticketGo: 0,
								ticketBack: 0,
								hotelDays: 0,
								hotelRate: 0,
								localTransport: 0,
								regionalTransport: 0,
								otherCost: 0
							}
						}
					: {})
			});

			const createdRec = Array.isArray(created) ? created[0] : created;
			if (createdRec?.id && rep && totalDays > 0) {
				await api
					.updateFinanceReportMeta(createdRec.id, {
						representationRate: rep.rate,
						representationDays: totalDays,
						updateCosts: false
					})
					.catch(() => null);
			}
			loadedFinanceMetaSpd = '';
			await loadRecords(spd);
			toast.success(`Form Laporan & Rincian Biaya untuk ${pimUser.name} berhasil ditambahkan.`);
		} catch (err) {
			toast.error(err?.message || 'Gagal menambahkan form Pimpinan.');
		} finally {
			addingPimpinanRecord = false;
			stopLoading();
		}
	}

	// Scope editor laporan: terpisah antara Laporan Pimpinan vs Laporan Staf / Pendamping
	let activeReportScope = 'staff';
	$: if (hasSeparatePimpinan && staffRecords.length === 0 && activeReportScope !== 'pimpinan') {
		activeReportScope = 'pimpinan';
	} else if (!hasSeparatePimpinan && activeReportScope !== 'staff') {
		activeReportScope = 'staff';
	}
	$: activeReportTargets = hasSeparatePimpinan
		? activeReportScope === 'pimpinan'
			? pimpinanRecords
			: staffRecords
		: allRecordsForSpd;

	$: record =
		allRecordsForSpd.find((r) => isEmployeeSelf(r)) ||
		allRecordsForSpd.find(
			(r) => r.email === $userStore.email || (r.employee && r.employee.email === $userStore.email)
		) ||
		allRecordsForSpd[0];
	$: activeReportRecord = hasSeparatePimpinan
		? activeReportScope === 'pimpinan'
			? pimpinanRecords[0]
			: staffRecords.find((r) => isEmployeeSelf(r)) || staffRecords[0] || record
		: record;
	$: activeScopeReportSource =
		activeReportTargets.find(
			(r) =>
				(r.reportData?.text && String(r.reportData.text).trim().length > 0) ||
				r.reportData?.hasFiles ||
				Number(r.reportData?.filesCount || 0) > 0
		) || activeReportRecord;
	$: sharedReportSource =
		allRecordsForSpd.find(
			(r) =>
				(r.reportData?.text && String(r.reportData.text).trim().length > 0) ||
				r.reportData?.hasFiles ||
				Number(r.reportData?.filesCount || 0) > 0
		) || record;

	function switchReportScope(scope) {
		if (activeReportScope === scope) return;
		activeReportScope = scope;
		loadedReportScopeKey = '';
		sharedTextLoaded = false;
		sharedFilesLoaded = false;
		reportText = '';
		uploadedFiles = [];
	}

	$: sppdUploadedCount = orderedRincianRecords.filter((r) => hasEmpSppd(r, empDocs)).length;
	$: stUploadedCount = orderedRincianRecords.filter((r) => hasEmpSuratTugas(r, empDocs)).length;

	$: isEditingOwnScope = Boolean(
		record && activeReportTargets.some((r) => r.id === record.id)
	);
	$: effectiveRecordForChecklist = record
		? {
				...record,
				reportData: {
					...(record.reportData || {}),
					text: isEditingOwnScope
						? reportText && reportText.trim()
							? reportText
							: fullReportContentByRecord[record.id]?.text ||
								sharedReportSource?.reportData?.text ||
								record.reportData?.text ||
								''
						: fullReportContentByRecord[record.id]?.text ||
							record.reportData?.text ||
							sharedReportSource?.reportData?.text ||
							'',
					files: isEditingOwnScope
						? uploadedFiles.length > 0
							? uploadedFiles
							: fullReportContentByRecord[record.id]?.files ||
								sharedReportSource?.reportData?.files ||
								record.reportData?.files ||
								[]
						: fullReportContentByRecord[record.id]?.files ||
							record.reportData?.files ||
							[],
					hasFiles: isEditingOwnScope
						? uploadedFiles.length > 0 ||
							(fullReportContentByRecord[record.id]?.files?.length || 0) > 0 ||
							Boolean(sharedReportSource?.reportData?.hasFiles) ||
							Boolean(record.reportData?.hasFiles)
						: (fullReportContentByRecord[record.id]?.files?.length || 0) > 0 ||
							Boolean(record.reportData?.hasFiles),
					filesCount: isEditingOwnScope
						? uploadedFiles.length > 0
							? uploadedFiles.length
							: fullReportContentByRecord[record.id]?.files?.length ||
								Number(sharedReportSource?.reportData?.filesCount || record.reportData?.filesCount || 0)
						: fullReportContentByRecord[record.id]?.files?.length ||
							Number(record.reportData?.filesCount || 0)
				},
				costs:
					localCosts && record.id && localCosts[record.id]?.costs
						? localCosts[record.id].costs
						: record.costs
			}
		: null;
	$: tripChecklist = (() => {
		if (!effectiveRecordForChecklist) return null;
		const base = getTripChecklist(effectiveRecordForChecklist);
		const totalEmp = orderedRincianRecords.length;
		if (totalEmp === 0) return base;

		const selfRec = orderedRincianRecords.find((r) => isEmployeeSelf(r));
		const selfMissingSt = selfRec ? !hasEmpSuratTugas(selfRec, empDocs) : false;
		const selfMissingSppd = selfRec ? !hasEmpSppd(selfRec, empDocs) : false;

		const allStDone = stUploadedCount === totalEmp;
		const allSppdDone = sppdUploadedCount === totalEmp;

		const updatedItems = base.items.map((item) => {
			if (item.key === 'surat_tugas') {
				return {
					...item,
					done: allStDone,
					detail: allStDone
						? `Semua berkas Surat Tugas tersedia (${stUploadedCount}/${totalEmp})`
						: `${stUploadedCount} dari ${totalEmp} pegawai mengunggah Surat Tugas${selfMissingSt ? ' (Akun Saya belum unggah)' : ''}`
				};
			}
			if (item.key === 'sppd') {
				return {
					...item,
					done: allSppdDone,
					detail: allSppdDone
						? `Semua berkas SPPD tersedia (${sppdUploadedCount}/${totalEmp})`
						: `${sppdUploadedCount} dari ${totalEmp} pegawai mengunggah SPPD${selfMissingSppd ? ' (Akun Saya belum unggah)' : ''}`
				};
			}
			return item;
		});

		const completedCount = updatedItems.filter((i) => i.done).length;
		const totalCount = updatedItems.length;
		const percent = totalCount > 0 ? Math.round((completedCount / totalCount) * 100) : 0;
		const missingSteps = updatedItems.filter((i) => !i.done && i.category === 'step').map((i) => i.label);
		const missingFiles = updatedItems.filter((i) => !i.done && i.category === 'file').map((i) => i.label);

		return {
			...base,
			completedCount,
			totalCount,
			percent,
			missingSteps,
			missingFiles,
			items: updatedItems
		};
	})();

	// Check if the current user is part of this SPD group
	$: isTeamOperator = isTeamOperatorAccount($userStore);
	$: isAssignedEmployeeInSpd = allRecordsForSpd.some((r) => isEmployeeSelf(r));
	$: isCreatorOfSpd = allRecordsForSpd.some(
		(r) =>
			($userStore?.id && String(r.creatorId || '') === String($userStore.id)) ||
			($userStore?.email &&
				r.email &&
				r.email.toLowerCase() === String($userStore.email).toLowerCase())
	);
	$: isUserInSpdGroup = isAssignedEmployeeInSpd || (isTeamOperator && isCreatorOfSpd);
	$: canEditLaporan = (() => {
		const role = ($userStore?.role || '').toLowerCase();
		if (role === 'kasubag') return false;
		if (role === 'super_admin' || role === 'tim_keuangan') return true;
		if (isTeamOperator) return isCreatorOfSpd;
		// Seluruh pegawai yang ditugaskan dalam SPD ini dapat mengisi & mengedit isi laporan kegiatan bersama
		return isAssignedEmployeeInSpd;
	})();

	// Allow access to all records if user is admin/kasubag.
	// If user is protokol, they can see and edit both 'laporan' and 'rincian'
	// for all members in the same SPD group.
	$: recordsList = allRecordsForSpd;

	// Use the same deterministic sort as admin/perdin page for consistent SPD sub-numbers
	$: nomorSpdPetugas = record ? String(record.sequenceNumber || 0).padStart(3, '0') : '000';

	let reportText = '';
	let loadedForSpd = '';
	let loadedReportScopeKey = '';
	let sharedTextLoaded = false;
	let sharedFilesLoaded = false;

	/** @type {Record<string, { text: string, files: any[], hydrated: boolean }>} */
	let fullReportContentByRecord = {};

	/** @type {Record<string, { suratTugasNumber: string, suratTugasDate: string, sppdFile: any, suratTugasFile: any, suratTugasPath: string, saving: boolean, dirty: boolean, hydrated: boolean }>} */
	let empDocs = {};

	// Prevent false positive "Not Found" error during initial SWR fetch
	let initialLoad = true;

	// Signatories
	let ppkName = '';
	let ppkNip = '';
	let bendaharaName = '';
	let bendaharaNip = '';

	/** @type {Array<{name: string, type: string, data: string, timestamp: string}>} */
	let uploadedFiles = [];
	let isDragging = false;

	// Preview Modal State
	let isPreviewOpen = false;
	/** @type {{name: string, type: string, data: string} | null} */
	let previewFile = null;

	// Split Hotel Modal State
	let showSplitHotelModal = false;
	/** @type {{ sourceEmpId: string | null, locationIndex: number, totalBill: number, days: any, selectedEmpIds: string[], isExtend: boolean, extendIdx: number }} */
	let splitHotelData = {
		sourceEmpId: null,
		locationIndex: 0,
		totalBill: 0,
		days: 0,
		selectedEmpIds: [],
		isExtend: false,
		extendIdx: -1
	};

	function openSplitHotelModal(empId, locationIndex, isExtend = false, extendIdx = -1) {
		try {
			const detail = localCosts[empId].costs.details[locationIndex];
			let totalBill = 0;
			let days = 0;

			if (isExtend && extendIdx > -1) {
				const extendCost = detail.additionalCosts[extendIdx];
				totalBill = (extendCost.hotelRate || 0) * (extendCost.hotelDays || 0);
				days = extendCost.hotelDays || 0;
			} else {
				totalBill = (detail.hotelRate || 0) * (detail.hotelDays || 0);
				days = detail.hotelDays || 0;
			}

			splitHotelData = {
				sourceEmpId: empId,
				locationIndex: locationIndex,
				totalBill: totalBill,
				days: days,
				selectedEmpIds: [empId], // Automatically select the initiator
				isExtend: isExtend,
				extendIdx: extendIdx
			};
			showSplitHotelModal = true;
		} catch (e) {
			console.error('Error opening split modal:', e);
			toast.error('Terjadi kesalahan sistem: ' + e.message);
		}
	}

	function toggleSplitEmp(empId) {
		if (splitHotelData.selectedEmpIds.includes(empId)) {
			splitHotelData.selectedEmpIds = splitHotelData.selectedEmpIds.filter((id) => id !== empId);
		} else {
			splitHotelData.selectedEmpIds = [...splitHotelData.selectedEmpIds, empId];
		}
	}

	function applySplitHotel() {
		const totalPeople = splitHotelData.selectedEmpIds.length;
		if (totalPeople === 0) {
			toast.error('Minimal 1 orang dipilih.');
			return;
		}
		if (splitHotelData.days <= 0) {
			toast.error('Durasi malam tidak boleh 0.');
			return;
		}

		const ratePerNightPerPerson = Math.round(
			splitHotelData.totalBill / totalPeople / splitHotelData.days
		);

		let sourceFile = null;
		if (splitHotelData.isExtend && splitHotelData.extendIdx > -1) {
			sourceFile =
				localCosts[splitHotelData.sourceEmpId].costs.details[splitHotelData.locationIndex]
					.additionalCosts[splitHotelData.extendIdx].file;

			// Apply to source person
			const sourceCost =
				localCosts[splitHotelData.sourceEmpId].costs.details[splitHotelData.locationIndex]
					.additionalCosts[splitHotelData.extendIdx];
			if (splitHotelData.selectedEmpIds.includes(splitHotelData.sourceEmpId)) {
				sourceCost.hotelRate = ratePerNightPerPerson;
				sourceCost.hotelDays = splitHotelData.days;
				sourceCost.amount = ratePerNightPerPerson * splitHotelData.days;
			} else {
				sourceCost.hotelRate = 0;
				sourceCost.hotelDays = 0;
				sourceCost.amount = 0;
			}
			recalculateTotal(splitHotelData.sourceEmpId);

			// Apply to selected others
			for (const empId of splitHotelData.selectedEmpIds.filter(
				(id) => id !== splitHotelData.sourceEmpId
			)) {
				if (localCosts[empId]) {
					// Ensure additionalCosts array exists
					if (!localCosts[empId].costs.details[splitHotelData.locationIndex].additionalCosts) {
						localCosts[empId].costs.details[splitHotelData.locationIndex].additionalCosts = [];
					}

					// We need to either update existing Extend Penginapan or add a new one
					let targetExtendIdx = localCosts[empId].costs.details[
						splitHotelData.locationIndex
					].additionalCosts.findIndex((c) => c.name === 'Extend Penginapan');

					if (targetExtendIdx === -1) {
						localCosts[empId].costs.details[splitHotelData.locationIndex].additionalCosts.push({
							name: 'Extend Penginapan',
							hotelRate: ratePerNightPerPerson,
							hotelDays: splitHotelData.days,
							amount: ratePerNightPerPerson * splitHotelData.days,
							file: sourceFile ? { ...sourceFile } : null
						});
					} else {
						const targetCost =
							localCosts[empId].costs.details[splitHotelData.locationIndex].additionalCosts[
								targetExtendIdx
							];
						targetCost.hotelRate = ratePerNightPerPerson;
						targetCost.hotelDays = splitHotelData.days;
						targetCost.amount = ratePerNightPerPerson * splitHotelData.days;
						if (sourceFile) {
							targetCost.file = { ...sourceFile };
						}
					}
					recalculateTotal(empId);
				}
			}
		} else {
			sourceFile =
				localCosts[splitHotelData.sourceEmpId].costs.details[splitHotelData.locationIndex]
					.hotelFile;

			// Apply to source person
			if (splitHotelData.selectedEmpIds.includes(splitHotelData.sourceEmpId)) {
				localCosts[splitHotelData.sourceEmpId].costs.details[
					splitHotelData.locationIndex
				].hotelRate = ratePerNightPerPerson;
				localCosts[splitHotelData.sourceEmpId].costs.details[
					splitHotelData.locationIndex
				].hotelDays = splitHotelData.days;
			} else {
				localCosts[splitHotelData.sourceEmpId].costs.details[
					splitHotelData.locationIndex
				].hotelRate = 0;
				localCosts[splitHotelData.sourceEmpId].costs.details[
					splitHotelData.locationIndex
				].hotelDays = 0;
			}
			recalculateTotal(splitHotelData.sourceEmpId);

			// Apply to selected others
			for (const empId of splitHotelData.selectedEmpIds.filter(
				(id) => id !== splitHotelData.sourceEmpId
			)) {
				if (localCosts[empId]) {
					localCosts[empId].costs.details[splitHotelData.locationIndex].hotelRate =
						ratePerNightPerPerson;
					localCosts[empId].costs.details[splitHotelData.locationIndex].hotelDays =
						splitHotelData.days;
					if (sourceFile) {
						localCosts[empId].costs.details[splitHotelData.locationIndex].hotelFile = {
							...sourceFile
						};
					}
					recalculateTotal(empId);
				}
			}
		}

		localCosts = { ...localCosts };
		showSplitHotelModal = false;
		toast.success(`Biaya penginapan dibagi ke ${totalPeople} orang.`);
	}

	let localCosts = {};

	$: if (recordsList.length > 0 && Object.keys(localCosts).length === 0) {
		recordsList.forEach((r) => {
			const locations = getLocations(r);
			let rawDetails = r.costs?.details;
			let details = Array.isArray(rawDetails)
				? [...rawDetails]
				: typeof rawDetails === 'string'
					? (() => {
							try {
								const p = JSON.parse(rawDetails);
								return Array.isArray(p) ? p : [];
							} catch {
								return [];
							}
						})()
					: [];

			// Migration for legacy data if details is empty but costs exist
			if (
				details.length === 0 &&
				r.costs &&
				(r.costs.hotelDays || r.costs.transportAmount || r.costs.ticketGo)
			) {
				details = [{ ...r.costs, details: undefined }];
			}

			// Normalize each detail item so nested properties are always arrays/safe
			details = details.map((d) => ({
				transportMode: d?.transportMode || 'Pesawat/Kendaraan Umum',
				regionalTransportType: d?.regionalTransportType || 'lumpsum',
				localTransportType: d?.localTransportType || 'add_cost',
				ticketGo: Number(d?.ticketGo || 0),
				ticketBack: Number(d?.ticketBack || 0),
				hotelDays: Number(d?.hotelDays || 0),
				hotelRate: Number(d?.hotelRate || 0),
				transportAmount: Number(d?.transportAmount || 0),
				localTransportAmount: Number(d?.localTransportAmount || 0),
				additionalCosts: Array.isArray(d?.additionalCosts) ? d.additionalCosts : [],
				boardingPassFiles: Array.isArray(d?.boardingPassFiles)
					? d.boardingPassFiles
					: d?.boardingPassFile
						? [d.boardingPassFile]
						: [],
				hotelFile: d?.hotelFile || null,
				ticketGoFile: d?.ticketGoFile || null,
				ticketBackFile: d?.ticketBackFile || null,
				transportFile: d?.transportFile || null,
				localTransportFile: d?.localTransportFile || null
			}));

			// Ensure details array matches locations length
			while (details.length < locations.length) {
				details.push({
					transportMode: 'Pesawat/Kendaraan Umum',
					regionalTransportType: 'lumpsum',
					localTransportType: 'add_cost',
					ticketGo: 0,
					ticketBack: 0,
					hotelDays: 0,
					hotelRate: 0,
					transportAmount: 0,
					localTransportAmount: 0,
					additionalCosts: [],
					boardingPassFiles: [],
					hotelFile: null,
					ticketGoFile: null,
					ticketBackFile: null,
					transportFile: null,
					localTransportFile: null
				});
			}

			localCosts[r.id] = {
				costs: {
					...(r.costs || {}),
					details: details,
					additionalCosts: Array.isArray(r.costs?.additionalCosts) ? r.costs.additionalCosts : []
				},
				totalCost: r.totalCost || 0,
				selectedLocationIndex: 0
			};
		});
		localCosts = { ...localCosts }; // Trigger reactivity
		updateTotals(recordsList, $provincesStore);
	}

	// Use a reactive statement that only depends on recordsList and provincesStore to prevent Svelte 5 infinite loops
	$: updateTotals(recordsList, $provincesStore);

	function isRegionalAtCost(detail) {
		return (
			detail?.regionalTransportType === 'at_cost' || detail?.regionalTransportType === 'add_cost'
		);
	}

	function isTransportCostItem(c) {
		return (
			c && c.name !== 'Extend Tiket' && c.name !== 'Extend Penginapan' && c.category !== 'mobil'
		);
	}

	function sumCarCosts(detail) {
		const list = Array.isArray(detail?.additionalCosts) ? detail.additionalCosts : [];
		return list.reduce(
			(sum, c) => (c?.category === 'mobil' ? sum + (Number(c.amount) || 0) : sum),
			0
		);
	}

	function sumRegionalAddCosts(detail) {
		const list = Array.isArray(detail?.additionalCosts) ? detail.additionalCosts : [];
		return list.reduce(
			(sum, c) => (isTransportCostItem(c) ? sum + (Number(c.amount) || 0) : sum),
			0
		);
	}

	function calcDetailNonSbmTotal(detail) {
		const addCostsList = Array.isArray(detail?.additionalCosts) ? detail.additionalCosts : [];
		const totalHotel =
			(Number(detail?.hotelDays) || 0) * (Number(detail?.hotelRate) || 0) +
			addCostsList.reduce(
				(sum, c) => (c.name === 'Extend Penginapan' ? sum + (Number(c.amount) || 0) : sum),
				0
			);

		const isCarMode = detail?.transportMode === 'Mobil';
		const totalMainTransport = isCarMode
			? sumCarCosts(detail)
			: Number(detail?.ticketGo || 0) +
				Number(detail?.ticketBack || 0) +
				addCostsList.reduce(
					(sum, c) =>
						c.name === 'Extend Tiket'
							? sum +
								(Number(c.ticketGo) || 0) +
								(Number(c.ticketBack) || 0) +
								(Number(c.amount) || 0)
							: sum,
					0
				);

		const totalRegional = isRegionalAtCost(detail)
			? sumRegionalAddCosts(detail)
			: Number(detail?.transportAmount || 0);

		return totalHotel + totalMainTransport + totalRegional;
	}

	function getAutoRepresentationInfo(empRecord) {
		if (!empRecord) return null;
		if ((empRecord.type || '').trim().toLowerCase() === 'luar_negeri') return null;

		let jabatan = empRecord.employee?.jabatan || '';
		if (!jabatan && isPimpinanRecord(empRecord) && empRecord.stakeholder) {
			const match = String(empRecord.stakeholder).match(/\(([^)]+)\)/);
			if (match && match[1]) jabatan = match[1].trim();
		}

		const rep = inferUangRepresentasi(
			{
				tingkatBiaya: empRecord.employee?.tingkatBiaya,
				jabatan,
				role: empRecord.employee?.role
			},
			'luar_kota'
		);
		if (!rep) return null;
		const days = Math.max(0, getTotalDays(empRecord));
		return {
			label: rep.label,
			rate: rep.rate,
			days,
			total: rep.rate * days
		};
	}

	function getRepresentationTotal(empRecord) {
		const autoRep = getAutoRepresentationInfo(empRecord);
		if (autoRep) return autoRep.total;
		if (!empRecord) return 0;
		const meta = financeMetaByRecord[empRecord.id];
		if (!meta) return 0;
		const rate = Number(meta.representationRate || 0);
		if (rate <= 0) return 0;
		const days = Number(meta.representationDays || 0) > 0
			? Number(meta.representationDays)
			: getTotalDays(empRecord);
		return rate * Math.max(0, days);
	}

	function updateTotals(records, provinces) {
		if (!records || Object.keys(localCosts).length === 0 || !provinces) return;
		let updated = false;
		for (let r of records) {
			const empId = r.id;
			if (
				localCosts[empId] &&
				localCosts[empId].costs &&
				Array.isArray(localCosts[empId].costs.details)
			) {
				const locations = getLocations(r);
				const breakdown = calculateMultiLocationBreakdown(locations, provinces);
				let grandTotal = 0;

				// Calculate total across all locations (anti-double-counting hari transisi)
				localCosts[empId].costs.details.forEach((detail, idx) => {
					const item = breakdown.perLocation[idx];
					let sbmTotal = item ? item.subtotal : 0;
					if (item && item.rate === 0 && localCosts[empId].costs?.dailyAllowanceRate) {
						sbmTotal = item.effectiveDays * Number(localCosts[empId].costs.dailyAllowanceRate || 0);
					}
					grandTotal += sbmTotal + calcDetailNonSbmTotal(detail);
				});
				grandTotal += getRepresentationTotal(r);

				if (localCosts[empId].totalCost !== grandTotal) {
					localCosts[empId].totalCost = grandTotal;
					updated = true;
				}
			}
		}
		if (updated) {
			localCosts = { ...localCosts };
		}
	}

	function getTotalDays(empRecord) {
		const locs = getLocations(empRecord);
		return calculateMultiLocationBreakdown(locs, $provincesStore).totalDays;
	}

	function getSbmRate(empRecord) {
		const locs = getLocations(empRecord);
		const { totalSbm, totalDays } = calculateMultiLocationBreakdown(locs, $provincesStore);
		if (totalDays > 0 && totalSbm > 0) return totalSbm / totalDays;
		return getRateForLocation(locs[0], empRecord);
	}

	function getTotalDailyAllowance(empRecord) {
		const locs = getLocations(empRecord);
		return calculateMultiLocationBreakdown(locs, $provincesStore).totalSbm;
	}

	function getLocations(empRecord) {
		if (empRecord?.locations && empRecord.locations.length > 0) {
			return empRecord.locations;
		}
		// SOTA: Cache fallback array onto the record object to prevent breaking Svelte {#each} reference equality
		if (!empRecord._fallbackLocations) {
			empRecord._fallbackLocations = [
				{
					startDate: empRecord?.startDate,
					endDate: empRecord?.endDate,
					province: empRecord?.province,
					location: empRecord?.location
				}
			];
		}
		return empRecord._fallbackLocations;
	}
	function getDaysForLocation(loc, empRecord = null, locationIndex = -1) {
		if (empRecord && locationIndex >= 0) {
			const breakdown = calculateMultiLocationBreakdown(getLocations(empRecord), $provincesStore);
			if (breakdown.perLocation[locationIndex]) {
				return breakdown.perLocation[locationIndex].effectiveDays;
			}
		}
		if (!loc?.startDate || !loc?.endDate) return 0;
		return calculateMultiLocationBreakdown([loc], $provincesStore).totalDays;
	}

	function getRateForLocation(loc, empRecord = null) {
		const domRate = findProvinceRate($provincesStore, loc?.province || '');
		if (domRate > 0) return domRate;
		if (empRecord) {
			const savedRate = Number(
				localCosts[empRecord.id]?.costs?.dailyAllowanceRate ||
					empRecord.costs?.dailyAllowanceRate ||
					0
			);
			if (savedRate > 0) return savedRate;
			if ((empRecord.type || '').trim().toLowerCase() === 'luar_negeri') {
				const countryInfo = findLuarNegeriRate(loc?.province || empRecord.province || '');
				if (countryInfo) {
					const gol = inferLuarNegeriGolongan(empRecord.employee);
					return Math.round(countryInfo.rates[gol] * getEffectiveUsdToIdrRate());
				}
			}
		}
		return 0;
	}

	function formatInputNumber(value) {
		if (value === undefined || value === null || value === '') return '';
		const numStr = value.toString().replace(/[^0-9]/g, '');
		if (!numStr) return '';
		return parseInt(numStr, 10).toLocaleString('id-ID');
	}

	function recalculateTotal(empId) {
		if (!localCosts[empId]) return;
		const record = recordsList.find((r) => r.id === empId);
		if (!record) return;

		const detailsList = Array.isArray(localCosts[empId].costs?.details)
			? localCosts[empId].costs.details
			: [];
		const breakdown = calculateMultiLocationBreakdown(getLocations(record), $provincesStore);
		localCosts[empId].totalCost =
			detailsList.reduce((acc, detail, idx) => {
				const item = breakdown.perLocation[idx];
				let sbmTotal = item ? item.subtotal : 0;
				if (item && item.rate === 0 && localCosts[empId].costs?.dailyAllowanceRate) {
					sbmTotal = item.effectiveDays * Number(localCosts[empId].costs.dailyAllowanceRate || 0);
				}
				return acc + sbmTotal + calcDetailNonSbmTotal(detail);
			}, 0) + getRepresentationTotal(record);
	}

	let typingTimer;

	function updateCost(empId, field, event, locationIndex) {
		const raw = event.target.value.replace(/[^0-9]/g, '');
		const num = parseInt(raw, 10);
		localCosts[empId].costs.details[locationIndex][field] = isNaN(num) ? undefined : num;

		// SOTA: Update input visually instantly via DOM, bypassing Svelte's heavy component diffing
		event.target.value = formatInputNumber(num);

		clearTimeout(typingTimer);
		typingTimer = setTimeout(() => {
			recalculateTotal(empId);
			localCosts = { ...localCosts };
		}, 300);
	}

	function updateAdditionalCostAmount(empId, index, event, locationIndex) {
		const raw = event.target.value.replace(/[^0-9]/g, '');
		const num = parseInt(raw, 10);
		localCosts[empId].costs.details[locationIndex].additionalCosts[index].amount = isNaN(num)
			? undefined
			: num;

		event.target.value = formatInputNumber(num);

		clearTimeout(typingTimer);
		typingTimer = setTimeout(() => {
			recalculateTotal(empId);
			localCosts = { ...localCosts };
		}, 300);
	}

	function addAdditionalCost(empId, locationIndex) {
		if (!localCosts[empId].costs.details[locationIndex].additionalCosts)
			localCosts[empId].costs.details[locationIndex].additionalCosts = [];
		localCosts[empId].costs.details[locationIndex].additionalCosts = [
			...localCosts[empId].costs.details[locationIndex].additionalCosts,
			{ name: '', amount: undefined, file: null, category: 'local' }
		];
		recalculateTotal(empId);
		localCosts = { ...localCosts };
	}

	function addCarExpense(empId, locationIndex, presetName = '') {
		if (!localCosts[empId].costs.details[locationIndex].additionalCosts)
			localCosts[empId].costs.details[locationIndex].additionalCosts = [];
		localCosts[empId].costs.details[locationIndex].additionalCosts = [
			...localCosts[empId].costs.details[locationIndex].additionalCosts,
			{ name: presetName, amount: undefined, file: null, category: 'mobil' }
		];
		recalculateTotal(empId);
		localCosts = { ...localCosts };
	}

	function addRegionalCost(empId, locationIndex) {
		if (!localCosts[empId].costs.details[locationIndex].additionalCosts)
			localCosts[empId].costs.details[locationIndex].additionalCosts = [];
		localCosts[empId].costs.details[locationIndex].additionalCosts = [
			...localCosts[empId].costs.details[locationIndex].additionalCosts,
			{ name: '', amount: undefined, file: null, category: 'regional' }
		];
		recalculateTotal(empId);
		localCosts = { ...localCosts };
	}

	function setRegionalTransportType(empId, locationIndex, mode) {
		localCosts[empId].costs.details[locationIndex].regionalTransportType = mode;
		recalculateTotal(empId);
		localCosts = { ...localCosts };
	}

	function setLocalTransportType(empId, locationIndex, mode) {
		localCosts[empId].costs.details[locationIndex].localTransportType = mode;
		recalculateTotal(empId);
		localCosts = { ...localCosts };
	}

	function addExtendTicket(empId, locationIndex) {
		if (!localCosts[empId].costs.details[locationIndex].additionalCosts)
			localCosts[empId].costs.details[locationIndex].additionalCosts = [];
		localCosts[empId].costs.details[locationIndex].additionalCosts = [
			...localCosts[empId].costs.details[locationIndex].additionalCosts,
			{ name: 'Extend Tiket', amount: undefined, file: null }
		];
		localCosts = { ...localCosts };
	}

	function addExtendPenginapan(empId, locationIndex) {
		if (!localCosts[empId].costs.details[locationIndex].additionalCosts)
			localCosts[empId].costs.details[locationIndex].additionalCosts = [];
		localCosts[empId].costs.details[locationIndex].additionalCosts = [
			...localCosts[empId].costs.details[locationIndex].additionalCosts,
			{ name: 'Extend Penginapan', amount: undefined, file: null }
		];
		localCosts = { ...localCosts };
	}

	function removeAdditionalCost(empId, index, locationIndex) {
		localCosts[empId].costs.details[locationIndex].additionalCosts = localCosts[
			empId
		].costs.details[locationIndex].additionalCosts.filter((_, i) => i !== index);
		recalculateTotal(empId);
		localCosts = { ...localCosts };
	}

	async function handleSpecificFileSelect(empId, e, field, locationIndex) {
		let file = e.target.files[0];
		if (!file) return;
		if (file.size > 10 * 1024 * 1024) {
			toast.error(`Ukuran file melebihi 10MB.`);
			e.target.value = '';
			return;
		}
		file = await compressImage(file);
		const path = await uploadAndGetPath(file);
		if (path) {
			localCosts[empId].costs.details[locationIndex][field] = {
				name: file.name,
				size: file.size,
				type: file.type,
				path: path
			};
			localCosts[empId].costsChanged = true;
			localCosts = { ...localCosts };
		}
		e.target.value = '';
	}

	async function handleBoardingPassFileSelect(empId, e, locationIndex) {
		let file = e.target.files[0];
		if (!file) return;
		if (file.size > 10 * 1024 * 1024) {
			toast.error(`Ukuran file melebihi 10MB.`);
			e.target.value = '';
			return;
		}

		const detail = localCosts[empId].costs.details[locationIndex];
		if (!detail.boardingPassFiles) {
			detail.boardingPassFiles = [];
			if (detail.boardingPassFile) {
				detail.boardingPassFiles.push(detail.boardingPassFile);
				delete detail.boardingPassFile;
			}
		}

		file = await compressImage(file);
		const path = await uploadAndGetPath(file);
		if (path) {
			localCosts[empId].costs.details[locationIndex].boardingPassFiles.push({
				name: file.name,
				size: file.size,
				type: file.type,
				path: path
			});
			localCosts[empId].costsChanged = true;
			localCosts = { ...localCosts };
		}
		e.target.value = '';
	}

	function removeBoardingPassFile(empId, index, locationIndex) {
		if (localCosts[empId].costs.details[locationIndex].boardingPassFiles) {
			localCosts[empId].costs.details[locationIndex].boardingPassFiles = localCosts[
				empId
			].costs.details[locationIndex].boardingPassFiles.filter((_, i) => i !== index);
		}
		localCosts[empId].costsChanged = true;
		localCosts = { ...localCosts };
	}

	function removeSpecificFile(empId, field, locationIndex) {
		localCosts[empId].costs.details[locationIndex][field] = null;
		localCosts[empId].costsChanged = true;
		localCosts = { ...localCosts };
	}

	function updateAdditionalExtendCost(empId, index, field, event, locationIndex) {
		const raw = event.target.value.replace(/[^0-9]/g, '');
		const num = parseInt(raw, 10);
		localCosts[empId].costs.details[locationIndex].additionalCosts[index][field] = isNaN(num)
			? undefined
			: num;

		event.target.value = formatInputNumber(num);

		clearTimeout(typingTimer);
		typingTimer = setTimeout(() => {
			recalculateTotal(empId);
			localCosts[empId].costsChanged = true;
			localCosts = { ...localCosts };
		}, 300);
	}

	function updateExtendPenginapanCost(empId, index, field, event, locationIndex) {
		const raw = event.target.value.replace(/[^0-9]/g, '');
		const num = parseInt(raw, 10);
		const cost = localCosts[empId].costs.details[locationIndex].additionalCosts[index];
		cost[field] = isNaN(num) ? undefined : num;
		cost.amount = (cost.hotelDays || 0) * (cost.hotelRate || 0);

		event.target.value = formatInputNumber(num);

		clearTimeout(typingTimer);
		typingTimer = setTimeout(() => {
			recalculateTotal(empId);
			localCosts[empId].costsChanged = true;
			localCosts = { ...localCosts };
		}, 300);
	}

	async function handleAdditionalExtendSpecificFileSelect(empId, e, field, index, locationIndex) {
		let file = e.target.files[0];
		if (!file) return;
		if (file.size > 10 * 1024 * 1024) {
			toast.error(`Ukuran file melebihi 10MB.`);
			e.target.value = '';
			return;
		}
		file = await compressImage(file);
		const path = await uploadAndGetPath(file);
		if (path) {
			localCosts[empId].costs.details[locationIndex].additionalCosts[index][field] = {
				name: file.name,
				size: file.size,
				type: file.type,
				path: path
			};
			localCosts[empId].costsChanged = true;
			localCosts = { ...localCosts };
		}
		e.target.value = '';
	}

	function removeAdditionalExtendSpecificFile(empId, field, index, locationIndex) {
		localCosts[empId].costs.details[locationIndex].additionalCosts[index][field] = null;
		localCosts[empId].costsChanged = true;
		localCosts = { ...localCosts };
	}

	async function handleAdditionalExtendBoardingPassSelect(empId, e, index, locationIndex) {
		let file = e.target.files[0];
		if (!file) return;
		if (file.size > 10 * 1024 * 1024) {
			toast.error(`Ukuran file melebihi 10MB.`);
			e.target.value = '';
			return;
		}

		const detail = localCosts[empId].costs.details[locationIndex].additionalCosts[index];
		if (!detail.boardingPassFiles) {
			detail.boardingPassFiles = [];
		}

		file = await compressImage(file);
		const path = await uploadAndGetPath(file);
		if (path) {
			localCosts[empId].costs.details[locationIndex].additionalCosts[index].boardingPassFiles.push({
				name: file.name,
				size: file.size,
				type: file.type,
				path: path
			});
			localCosts[empId].costsChanged = true;
			localCosts = { ...localCosts };
		}
		e.target.value = '';
	}

	function removeAdditionalExtendBoardingPass(empId, bpIndex, index, locationIndex) {
		if (localCosts[empId].costs.details[locationIndex].additionalCosts[index].boardingPassFiles) {
			localCosts[empId].costs.details[locationIndex].additionalCosts[index].boardingPassFiles =
				localCosts[empId].costs.details[locationIndex].additionalCosts[
					index
				].boardingPassFiles.filter((_, i) => i !== bpIndex);
		}
		localCosts[empId].costsChanged = true;
		localCosts = { ...localCosts };
	}

	async function handleAdditionalFileSelect(empId, e, index, locationIndex) {
		let file = e.target.files[0];
		if (!file) return;
		if (file.size > 10 * 1024 * 1024) {
			toast.error(`Ukuran file melebihi 10MB.`);
			e.target.value = '';
			return;
		}
		file = await compressImage(file);
		const path = await uploadAndGetPath(file);
		if (path) {
			localCosts[empId].costs.details[locationIndex].additionalCosts[index].file = {
				name: file.name,
				size: file.size,
				type: file.type,
				path: path
			};
			localCosts[empId].costsChanged = true;
			localCosts = { ...localCosts };
		}
		e.target.value = '';
	}

	function removeAdditionalFile(empId, index, locationIndex) {
		localCosts[empId].costs.details[locationIndex].additionalCosts[index].file = null;
		localCosts[empId].costsChanged = true;
		localCosts = { ...localCosts };
	}

	function viewFilePreview(file) {
		if (file && file.data) {
			const win = window.open();
			if (win) {
				win.document.write(
					`<iframe src="${file.data}" frameborder="0" style="border:0; top:0px; left:0px; bottom:0px; right:0px; width:100%; height:100%;" allowfullscreen></iframe>`
				);
			}
		}
	}

	/** @param {{name: string, type: string, data: string}} file */
	function openPreview(file) {
		previewFile = file;
		isPreviewOpen = true;
	}

	function normalizeFileObj(raw) {
		if (!raw || typeof raw !== 'object' || Array.isArray(raw) || Object.keys(raw).length === 0) {
			return null;
		}
		if (!raw.path && !raw.url && !raw.blobUrl && !raw.data && !raw.name) {
			return null;
		}
		const inferType =
			raw.type ||
			((raw.name || raw.path || '').toLowerCase().endsWith('.pdf')
				? 'application/pdf'
				: 'image/jpeg');
		return {
			...raw,
			name: raw.name || getDisplayName(raw.path || 'Dokumen'),
			type: inferType,
			blobUrl: raw.blobUrl || getBlobUrl(raw)
		};
	}

	function buildFallbackStFileFromPath(stPath) {
		if (!stPath || typeof stPath !== 'string' || !stPath.trim()) return null;
		const clean = stPath.trim();
		const isPdf = clean.toLowerCase().endsWith('.pdf');
		return {
			name: getDisplayName(clean) || 'Surat_Tugas' + (isPdf ? '.pdf' : '.jpg'),
			type: isPdf ? 'application/pdf' : 'image/jpeg',
			path: clean,
			blobUrl: getBlobUrl({ path: clean })
		};
	}

	function formatDateInputValue(val) {
		if (!val || val === '0001-01-01T00:00:00Z') return '';
		const d = new Date(val);
		if (isNaN(d.getTime()) || d.getFullYear() <= 1900) return '';
		return d.toISOString().split('T')[0];
	}

	function hasEmpSppd(empRecord, docsMap) {
		const doc = docsMap?.[empRecord?.id];
		if (doc && doc.hydrated) return Boolean(doc.sppdFile);
		return Boolean(
			normalizeFileObj(doc?.sppdFile) ||
				empRecord?.reportData?.hasSppdFile ||
				normalizeFileObj(empRecord?.reportData?.sppdFile)
		);
	}

	function hasEmpSuratTugas(empRecord, docsMap) {
		const doc = docsMap?.[empRecord?.id];
		if (doc && doc.hydrated) return Boolean(doc.suratTugasFile);
		return Boolean(
			normalizeFileObj(doc?.suratTugasFile) ||
				empRecord?.suratTugasPath ||
				empRecord?.reportData?.hasSuratTugasFile ||
				normalizeFileObj(empRecord?.reportData?.suratTugasFile)
		);
	}

	// Reset state saat berpindah SPD
	$: if (spd && decodeURIComponent(spd) !== loadedForSpd && allRecordsForSpd.length > 0) {
		loadedForSpd = decodeURIComponent(spd);
		loadedReportScopeKey = '';
		reportText = '';
		uploadedFiles = [];
		sharedTextLoaded = false;
		sharedFilesLoaded = false;
		empDocs = {};
		fullRecordFetchedFor = new Set();
		fullReportContentByRecord = {};
	}

	// Muat isi laporan & foto sesuai scope aktif (Pimpinan vs Staf / Pendamping)
	$: currentScopeKey = `${loadedForSpd}::${activeReportScope}::${activeReportRecord?.id || ''}`;
	$: if (
		activeReportRecord &&
		currentScopeKey &&
		loadedReportScopeKey !== currentScopeKey
	) {
		const cachedFromTargets = activeReportTargets
			.map((r) => fullReportContentByRecord[r.id])
			.find((c) => c && c.hydrated && ((c.text && c.text.trim()) || (c.files && c.files.length > 0)));
		const targetTxt =
			cachedFromTargets?.text ?? activeScopeReportSource?.reportData?.text ?? '';
		const targetFiles =
			cachedFromTargets?.files ??
			(Array.isArray(activeScopeReportSource?.reportData?.files)
				? activeScopeReportSource.reportData.files
				: []);
		reportText = targetTxt;
		uploadedFiles = targetFiles;
		sharedTextLoaded = Boolean(targetTxt) || Boolean(cachedFromTargets?.hydrated);
		sharedFilesLoaded = targetFiles.length > 0 || Boolean(cachedFromTargets?.hydrated);
		loadedReportScopeKey = currentScopeKey;
	}

	// Inisialisasi slot dokumen SPPD & ST per pegawai dari allRecordsForSpd
	$: if (allRecordsForSpd.length > 0) {
		let docsChanged = false;
		const nextDocs = { ...empDocs };
		for (const emp of allRecordsForSpd) {
			if (!nextDocs[emp.id]) {
				const rawSppd = normalizeFileObj(emp.reportData?.sppdFile);
				const rawSt =
					normalizeFileObj(emp.reportData?.suratTugasFile) ||
					buildFallbackStFileFromPath(emp.suratTugasPath);
				nextDocs[emp.id] = {
					suratTugasNumber: emp.suratTugasNumber || '',
					suratTugasDate: formatDateInputValue(emp.suratTugasDate),
					sppdFile: rawSppd,
					suratTugasFile: rawSt,
					suratTugasPath: emp.suratTugasPath || rawSt?.path || '',
					saving: false,
					dirty: false,
					hydrated: false
				};
				docsChanged = true;
			}
		}
		if (docsChanged) {
			empDocs = nextDocs;
		}
	}

	// [ANTI-OOM FIX]: Fetch data lengkap (file base64/path) untuk SEMUA pegawai dalam SPD ini
	let fullRecordFetchedFor = new Set();
	$: if (allRecordsForSpd.length > 0) {
		const missingIds = allRecordsForSpd
			.map((r) => r.id)
			.filter((id) => id && !fullRecordFetchedFor.has(id));
		if (missingIds.length > 0) {
			for (const id of missingIds) {
				fullRecordFetchedFor.add(id);
				fetchFullRecordData(id);
			}
			fullRecordFetchedFor = fullRecordFetchedFor;
		}
	}

	async function fetchFullRecordData(id) {
		try {
			const res = await api.getRecordById(id);
			if (res) {
				// 1. Simpan cache konten laporan per record agar perpindahan scope Pimpinan/Staf mulus
				const rawFiles = Array.isArray(res.reportData?.files) ? res.reportData.files : [];
				const processedFiles = [];
				for (let f of rawFiles) {
					processedFiles.push({
						...f,
						blobUrl: getBlobUrl(f),
						thumbnailUrl: await generateThumbnailUrl(f)
					});
				}
				const fetchedText = res.reportData?.text || '';
				fullReportContentByRecord = {
					...fullReportContentByRecord,
					[id]: {
						text: fetchedText,
						files: processedFiles,
						hydrated: true
					}
				};

				// Terapkan ke editor jika id ini termasuk scope laporan aktif & belum diubah
				if (activeReportTargets.some((t) => t.id === id)) {
					if (!sharedTextLoaded && !reportText && fetchedText) {
						reportText = fetchedText;
						sharedTextLoaded = true;
					}
					if (!sharedFilesLoaded && uploadedFiles.length === 0 && processedFiles.length > 0) {
						uploadedFiles = processedFiles;
						sharedFilesLoaded = true;
					}
				}

				// 2. Pulihkan berkas SPPD & Surat Tugas milik masing-masing pegawai
				const existing = empDocs[id] || {
					suratTugasNumber: '',
					suratTugasDate: '',
					sppdFile: null,
					suratTugasFile: null,
					suratTugasPath: '',
					saving: false,
					dirty: false,
					hydrated: false
				};
				const resSppd = normalizeFileObj(res.reportData?.sppdFile);
				const resSt =
					normalizeFileObj(res.reportData?.suratTugasFile) ||
					buildFallbackStFileFromPath(res.suratTugasPath);
				if (!existing.dirty) {
					empDocs = {
						...empDocs,
						[id]: {
							...existing,
							suratTugasNumber: res.suratTugasNumber || existing.suratTugasNumber || '',
							suratTugasDate: formatDateInputValue(res.suratTugasDate) || existing.suratTugasDate || '',
							sppdFile: resSppd,
							suratTugasFile: resSt,
							suratTugasPath: res.suratTugasPath || resSt?.path || '',
							hydrated: true
						}
					};
				} else {
					empDocs = {
						...empDocs,
						[id]: {
							...existing,
							hydrated: true
						}
					};
				}

				// 3. Pulihkan Kwitansi Rincian Biaya (Files Base64/Uploads)
				if (localCosts[id] && res.costs) {
					const lCost = localCosts[id].costs;
					lCost.receiptFiles = res.costs.receiptFiles;
					lCost.ticketGoFile = res.costs.ticketGoFile;
					lCost.ticketBackFile = res.costs.ticketBackFile;
					lCost.boardingPassFile = res.costs.boardingPassFile;
					lCost.hotelFile = res.costs.hotelFile;
					lCost.transportFile = res.costs.transportFile;
					lCost.additionalCosts = Array.isArray(res.costs.additionalCosts)
						? res.costs.additionalCosts
						: [];

					if (Array.isArray(res.costs.details) && Array.isArray(lCost.details)) {
						res.costs.details.forEach((d, idx) => {
							if (lCost.details[idx]) {
								lCost.details[idx].boardingPassFiles = Array.isArray(d?.boardingPassFiles)
									? d.boardingPassFiles
									: [];
								lCost.details[idx].ticketGoFile = d?.ticketGoFile || null;
								lCost.details[idx].ticketBackFile = d?.ticketBackFile || null;
								lCost.details[idx].hotelFile = d?.hotelFile || null;
								lCost.details[idx].transportFile = d?.transportFile || null;
								lCost.details[idx].localTransportFile = d?.localTransportFile || null;
								lCost.details[idx].regionalTransportType =
									d?.regionalTransportType || lCost.details[idx].regionalTransportType || 'lumpsum';
								lCost.details[idx].localTransportType =
									d?.localTransportType || lCost.details[idx].localTransportType || 'add_cost';
								lCost.details[idx].localTransportAmount = Number(
									d?.localTransportAmount ?? lCost.details[idx].localTransportAmount ?? 0
								);
								lCost.details[idx].additionalCosts = Array.isArray(d?.additionalCosts)
									? d.additionalCosts
									: [];
							}
						});
					}
					localCosts = { ...localCosts }; // Picu reaktivitas Svelte
				}
			}
		} catch (e) {
			console.warn('[AntiGravity] Gagal mengambil data tunggal Base64', e);
		}
	}

	onMount(async () => {
		fetchCurrentUsdToIdrRate().catch(() => {});
		try {
			const hasSpd = $recordsStore.some((r) => r.spd === decodeURIComponent(spd));
			if (!hasSpd) {
				await loadRecords(spd);
			}
		} catch (e) {
			console.error('Error loading records in onMount:', e);
		} finally {
			initialLoad = false;
		}
	});

	/** @param {File[]} files */
	async function processFiles(files) {
		if (uploadedFiles.length + files.length > 6) {
			toast.error('Maksimal 6 file yang diperbolehkan.');
			return;
		}
		for (let file of files) {
			if (file.size > 10 * 1024 * 1024) {
				toast.error(`File ${file.name} terlalu besar. Maksimal 10MB.`);
				continue;
			}

			if (!file.type.startsWith('image/')) {
				toast.error(
					`File ${file.name} tidak didukung. Hanya file gambar yang diperbolehkan untuk dokumentasi.`
				);
				continue;
			}

			file = await compressImage(file);
			const path = await uploadAndGetPath(file);
			if (path) {
				const bUrl = getBlobUrl({ path: path });
				const thumbUrl = await generateThumbnailUrl({ path: path, type: file.type });
				uploadedFiles = [
					...uploadedFiles,
					{
						name: file.name,
						type: file.type,
						path: path,
						blobUrl: bUrl,
						thumbnailUrl: thumbUrl,
						timestamp: new Date(file.lastModified).toISOString()
					}
				];
				sharedFilesLoaded = true;
			}
		}
	}
	/** @param {Event} event */
	function handleFileChange(event) {
		// @ts-ignore
		const selectedFiles = Array.from(event.target.files);
		processFiles(selectedFiles);
		// @ts-ignore
		event.target.value = '';
	}

	function updateEmpDocField(empId, patch) {
		const prev = empDocs[empId] || {
			suratTugasNumber: '',
			suratTugasDate: '',
			sppdFile: null,
			suratTugasFile: null,
			suratTugasPath: '',
			saving: false,
			dirty: false,
			hydrated: true
		};
		empDocs = {
			...empDocs,
			[empId]: {
				...prev,
				...patch
			}
		};
	}

	async function saveEmployeeDocs(empRecord, { silent = false, successMessage = '' } = {}) {
		if (!empRecord || !canEditEmployeeDocs(empRecord)) return false;
		const doc = empDocs[empRecord.id];
		if (!doc) return false;

		updateEmpDocField(empRecord.id, { saving: true });
		try {
			const cleanStPath = doc.suratTugasFile?.path || '';
			await updateRecord(empRecord.id, {
				suratTugasNumber: (doc.suratTugasNumber || '').trim(),
				suratTugasDate: doc.suratTugasDate
					? new Date(doc.suratTugasDate).toISOString()
					: null,
				suratTugasPath: cleanStPath,
				syncReport: false,
				reportData: {
					sppdFile: doc.sppdFile || null,
					suratTugasFile: doc.suratTugasFile || null
				}
			});
			updateEmpDocField(empRecord.id, {
				saving: false,
				dirty: false,
				hydrated: true,
				suratTugasPath: cleanStPath
			});
			if (!silent) {
				toast.success(
					successMessage ||
						`Data Surat Tugas & SPPD ${empRecord.employee?.name || 'pegawai'} berhasil disimpan.`
				);
			}
			return true;
		} catch (err) {
			updateEmpDocField(empRecord.id, { saving: false });
			if (!silent) {
				toast.error(err?.message || 'Gagal menyimpan berkas Surat Tugas / SPPD.');
			}
			return false;
		}
	}

	async function handleEmpSppdFileChange(empRecord, event) {
		if (!empRecord || !canEditEmployeeDocs(empRecord)) return;
		// @ts-ignore
		let file = event.target.files?.[0];
		if (!file) return;
		if (file.size > 10 * 1024 * 1024) {
			toast.error('File SPPD terlalu besar. Maksimal 10MB.');
			// @ts-ignore
			event.target.value = '';
			return;
		}
		file = await compressImage(file);
		const path = await uploadAndGetPath(file);
		if (path) {
			const nextSppd = {
				name: file.name,
				type: file.type,
				path: path,
				blobUrl: getBlobUrl({ path }),
				timestamp: new Date(file.lastModified).toISOString()
			};
			updateEmpDocField(empRecord.id, {
				sppdFile: nextSppd,
				hydrated: true,
				dirty: true
			});
			await saveEmployeeDocs(empRecord, {
				successMessage: `SPPD ${empRecord.employee?.name || 'pegawai'} berhasil diunggah.`
			});
		}
		// @ts-ignore
		event.target.value = '';
	}

	async function removeEmpSppdFile(empRecord) {
		if (!empRecord || !canEditEmployeeDocs(empRecord)) return;
		updateEmpDocField(empRecord.id, {
			sppdFile: null,
			hydrated: true,
			dirty: true
		});
		await saveEmployeeDocs(empRecord, {
			successMessage: `Berkas SPPD ${empRecord.employee?.name || 'pegawai'} berhasil dihapus.`
		});
	}

	async function handleEmpSuratTugasFileChange(empRecord, event) {
		if (!empRecord || !canEditEmployeeDocs(empRecord)) return;
		// @ts-ignore
		let file = event.target.files?.[0];
		if (!file) return;
		if (file.size > 10 * 1024 * 1024) {
			toast.error('File Surat Tugas terlalu besar. Maksimal 10MB.');
			// @ts-ignore
			event.target.value = '';
			return;
		}
		file = await compressImage(file);
		const path = await uploadAndGetPath(file);
		if (path) {
			const nextSt = {
				name: file.name,
				type: file.type,
				path: path,
				blobUrl: getBlobUrl({ path }),
				timestamp: new Date(file.lastModified).toISOString()
			};
			updateEmpDocField(empRecord.id, {
				suratTugasFile: nextSt,
				suratTugasPath: path,
				hydrated: true,
				dirty: true
			});
			await saveEmployeeDocs(empRecord, {
				successMessage: `Surat Tugas ${empRecord.employee?.name || 'pegawai'} berhasil diunggah.`
			});
		}
		// @ts-ignore
		event.target.value = '';
	}

	async function removeEmpSuratTugasFile(empRecord) {
		if (!empRecord || !canEditEmployeeDocs(empRecord)) return;
		updateEmpDocField(empRecord.id, {
			suratTugasFile: null,
			suratTugasPath: '',
			hydrated: true,
			dirty: true
		});
		await saveEmployeeDocs(empRecord, {
			successMessage: `Berkas Surat Tugas ${empRecord.employee?.name || 'pegawai'} berhasil dihapus.`
		});
	}

	function handleDragOver(e) {
		e.preventDefault();
		isDragging = true;
	}

	/** @param {DragEvent} e */
	function handleDragLeave(e) {
		e.preventDefault();
		isDragging = false;
	}

	/** @param {DragEvent} e */
	function handleDrop(e) {
		e.preventDefault();
		isDragging = false;
		if (e.dataTransfer.files && e.dataTransfer.files.length > 0) {
			const droppedFiles = Array.from(e.dataTransfer.files).filter(
				(f) =>
					f.type.startsWith('image/') ||
					f.type === 'application/pdf' ||
					f.type === 'application/vnd.openxmlformats-officedocument.wordprocessingml.document'
			);
			if (droppedFiles.length !== e.dataTransfer.files.length) {
				toast.warning('Beberapa file diabaikan. Hanya gambar, PDF, dan Word yang diperbolehkan.');
			}
			processFiles(droppedFiles);
		}
	}

	/** @param {number} index */
	function removeFile(index) {
		uploadedFiles = uploadedFiles.filter((_, i) => i !== index);
		sharedFilesLoaded = true;
	}

	async function flushDirtyEmployeeDocs() {
		const dirtyRecords = orderedRincianRecords.filter(
			(r) => empDocs[r.id]?.dirty && canEditEmployeeDocs(r)
		);
		for (const r of dirtyRecords) {
			await saveEmployeeDocs(r, { silent: true });
		}
	}

	async function saveDraftLaporan() {
		if (!canEditLaporan) {
			toast.error('Mode hanya lihat. Anda tidak dapat mengedit laporan milik petugas lain.');
			return;
		}
		const primary = activeReportRecord || activeReportTargets[0] || record || recordsList[0];
		if (!primary) return;

		const words = countReportWords(reportText);
		if (words > 2000) {
			toast.error(`Laporan terlalu panjang (${words} kata). Maksimal 2.000 kata.`);
			return;
		}

		startLoading();
		try {
			await flushDirtyEmployeeDocs();
			await updateRecord(primary.id, {
				reportStatus: 'Draft',
				syncReport: true,
				reportData: {
					text: reportText,
					files: uploadedFiles,
					lastDraftSavedAt: new Date().toISOString()
				}
			});
			const nextContentCache = { ...fullReportContentByRecord };
			for (const tgt of activeReportTargets) {
				nextContentCache[tgt.id] = {
					text: reportText,
					files: uploadedFiles,
					hydrated: true
				};
			}
			fullReportContentByRecord = nextContentCache;
			await loadRecords(spd);
			const scopeLabel = hasSeparatePimpinan
				? activeReportScope === 'pimpinan'
					? 'Laporan Pimpinan'
					: 'Laporan Staf / Pendamping'
				: 'Laporan Kegiatan';
			toast.success(`Draf ${scopeLabel} berhasil disimpan.`);
		} catch (error) {
			toast.error('Gagal menyimpan draf laporan. Silakan coba lagi.');
			console.error('Save draft report error:', error);
		} finally {
			stopLoading();
		}
	}

	async function submitLaporan() {
		if (!canEditLaporan) {
			toast.error('Mode hanya lihat. Anda tidak dapat mengedit laporan milik petugas lain.');
			return;
		}
		if (!extractPlainText(reportText)) {
			toast.error('Isi laporan tidak boleh kosong.');
			return;
		}

		const words = countReportWords(reportText);
		if (words > 2000) {
			toast.error(`Laporan terlalu panjang (${words} kata). Maksimal 2.000 kata.`);
			return;
		}

		if (uploadedFiles.length === 0) {
			toast.error('Harap unggah minimal 1 dokumentasi.');
			return;
		}

		const primary = activeReportRecord || activeReportTargets[0] || record || recordsList[0];
		if (!primary) return;

		startLoading();
		try {
			await flushDirtyEmployeeDocs();
			await updateRecord(primary.id, {
				reportStatus: 'Completed',
				syncReport: true,
				reportData: {
					text: reportText,
					files: uploadedFiles,
					submittedAt: new Date().toISOString()
				}
			});
			const nextContentCache = { ...fullReportContentByRecord };
			for (const tgt of activeReportTargets) {
				nextContentCache[tgt.id] = {
					text: reportText,
					files: uploadedFiles,
					hydrated: true
				};
			}
			fullReportContentByRecord = nextContentCache;
			await loadRecords(spd);

			// Jika perjalanan bersama Pimpinan dan laporan sisi satunya belum Completed, tetap di halaman agar mudah dilengkapi
			if (hasSeparatePimpinan) {
				const otherRecords = activeReportScope === 'pimpinan' ? staffRecords : pimpinanRecords;
				const otherStillPending =
					otherRecords.length > 0 && otherRecords.some((r) => r.reportStatus !== 'Completed');
				const doneLabel =
					activeReportScope === 'pimpinan' ? 'Laporan Pimpinan' : 'Laporan Staf / Pendamping';
				const nextLabel =
					activeReportScope === 'pimpinan' ? 'Laporan Staf / Pendamping' : 'Laporan Pimpinan';
				if (otherStillPending) {
					toast.success(`${doneLabel} berhasil dikirim! Anda juga dapat melengkapi ${nextLabel}.`);
					return;
				}
			}

			clearStores();
			toast.success('Laporan Kegiatan berhasil disubmit.');
			await invalidateAll();
			goto(
				(record?.type || '').trim().toLowerCase() === 'luar_negeri'
					? '/dashboard/luar-negeri/laporan'
					: '/dashboard/laporan'
			);
		} catch (error) {
			toast.error('Gagal mensubmit laporan. Silakan coba lagi.');
			console.error('Submit report error:', error);
		} finally {
			stopLoading();
		}
	}

	function isEmployeeSelf(empRecord) {
		if (!empRecord || !$userStore) return false;
		if (
			$userStore.id &&
			(String(empRecord.employeeId || '') === String($userStore.id) ||
				String(empRecord.employee?.id || '') === String($userStore.id))
		) {
			return true;
		}
		if (
			$userStore.email &&
			empRecord.employee?.email &&
			empRecord.employee.email.toLowerCase() === String($userStore.email).toLowerCase()
		) {
			return true;
		}
		return false;
	}

	function isRecordCreator(empRecord) {
		if (!empRecord || !$userStore) return false;
		if ($userStore.id && String(empRecord.creatorId || '') === String($userStore.id)) {
			return true;
		}
		if (
			$userStore.email &&
			empRecord.email &&
			empRecord.email.toLowerCase() === String($userStore.email).toLowerCase()
		) {
			return true;
		}
		return false;
	}

	function isOwnRecord(empRecord) {
		if (!empRecord || !$userStore) return false;
		if (isEmployeeSelf(empRecord)) return true;
		// Hanya akun operator tim (Pendamping Sekjen/Stafsus/Sahli) yang mendapat izin edit via creatorId
		if (isTeamOperatorAccount($userStore) && isRecordCreator(empRecord)) {
			return true;
		}
		return false;
	}

	function canEditEmployeeRincian(empRecord) {
		if ($userStore.role === 'kasubag') return false;
		if ($userStore.role === 'super_admin' || $userStore.role === 'tim_keuangan') return true;
		// Pendamping/staf yang ikut bertugas dalam SPD yang sama dapat menginputkan Rincian Biaya & Representasi Pimpinan
		if (isPimpinanRecord(empRecord) && isUserInSpdGroup) return true;
		// Untuk staf riil: hanya bisa edit rincian biaya miliknya sendiri (staf lain = Hanya Lihat)
		return isOwnRecord(empRecord);
	}

	function canEditEmployeeDocs(empRecord) {
		if (!empRecord) return false;
		const role = ($userStore?.role || '').toLowerCase();
		if (role === 'kasubag') return false;
		if (role === 'super_admin' || role === 'tim_keuangan') return true;
		// Pendamping/staf dalam SPD yang sama tetap dapat membantu mengunggah ST & SPPD Pimpinan
		if (isPimpinanRecord(empRecord) && isUserInSpdGroup) return true;
		// Setiap staf yang login hanya dapat mengunggah/mengubah SPPD & ST miliknya sendiri
		return isOwnRecord(empRecord);
	}

	function canEditFinanceMeta(empRecord) {
		if (
			$userStore.role === 'super_admin' ||
			$userStore.role === 'tim_keuangan' ||
			$userStore.role === 'kasubag'
		) {
			return true;
		}
		if (isPimpinanRecord(empRecord) && isUserInSpdGroup) return true;
		return isOwnRecord(empRecord);
	}

	// Administrasi SPM & DRPP per travel_record_id (sinkron ke Laporan Keuangan .xlsx)
	let financeMetaByRecord = {};
	let savingFinanceMetaId = '';
	let loadedFinanceMetaSpd = '';

	function defaultFinanceMeta() {
		return {
			spmNumber: '',
			spmDate: '',
			drppNumber: '',
			originCity: 'Jakarta',
			transportCarrier: '',
			hotelName: '',
			ticketGoNumber: '',
			ticketBackNumber: '',
			hotel30Nights: 0,
			hotel30BaseRate: 0,
			representationRate: 0,
			representationDays: 0,
			receivedAmount: 0,
			refundDate: '',
			refundAmount: 0
		};
	}

	async function loadFinanceMetaForSpd(spdParam) {
		if (!spdParam) return;
		const decoded = decodeURIComponent(spdParam);
		loadedFinanceMetaSpd = decoded;
		try {
			const res = await api.getFinanceReport({ search: decoded });
			const nextMap = { ...financeMetaByRecord };
			for (const row of res?.rows || []) {
				if (row.spd === decoded) {
					nextMap[row.recordId] = {
						spmNumber: row.spmNumber || '',
						spmDate: row.spmDateStr || '',
						drppNumber: row.drppNumber || '',
						originCity: row.originCity || 'Jakarta',
						transportCarrier: row.transportCarrier || '',
						hotelName: row.hotelName || '',
						ticketGoNumber: row.ticketGoNumber || '',
						ticketBackNumber: row.ticketBackNumber || '',
						hotel30Nights: Number(row.hotel30Nights || 0),
						hotel30BaseRate: Number(row.hotel30BaseRate || 0),
						representationRate: Number(row.representationRate || 0),
						representationDays: Number(row.representationDays || 0),
						receivedAmount: Number(row.receivedAmount || 0),
						refundDate: row.refundDateStr || '',
						refundAmount: Number(row.refundAmount || 0)
					};
				}
			}
			financeMetaByRecord = nextMap;
			// Hitung ulang total biaya setelah Uang Representasi dimuat dari finance_report_meta
			for (const r of recordsList) {
				if (localCosts[r.id]) {
					recalculateTotal(r.id);
				}
			}
			localCosts = { ...localCosts };
		} catch {
			// Non-blocking fallback
		}
	}

	$: if (spd && recordsList.length > 0) {
		let changed = false;
		const nextMap = { ...financeMetaByRecord };
		for (const r of recordsList) {
			if (!nextMap[r.id]) {
				const initMeta = defaultFinanceMeta();
				// Auto-default Uang Representasi SBM 28.2 bagi Pimpinan / Eselon I / Eselon II
				const defaultRep = inferUangRepresentasi(r.employee, 'luar_kota');
				if (defaultRep && (r.type || '').toLowerCase() !== 'luar_negeri') {
					initMeta.representationRate = defaultRep.rate;
					initMeta.representationDays = getTotalDays(r);
				}
				nextMap[r.id] = initMeta;
				changed = true;
			}
		}
		if (changed) {
			financeMetaByRecord = nextMap;
		}
		if (loadedFinanceMetaSpd !== decodeURIComponent(spd)) {
			loadFinanceMetaForSpd(spd);
		}
	}

	async function saveFinanceMetaForRecord(empRecord, silent = false) {
		if (!empRecord || !canEditFinanceMeta(empRecord)) return;
		const meta = { ...(financeMetaByRecord[empRecord.id] || defaultFinanceMeta()) };
		const autoRep = getAutoRepresentationInfo(empRecord);
		if (autoRep) {
			meta.representationRate = autoRep.rate;
			meta.representationDays = autoRep.days;
		}
		if (!silent) savingFinanceMetaId = empRecord.id;
		try {
			await api.updateFinanceReportMeta(empRecord.id, {
				...meta,
				updateCosts: false
			});
			if (!silent) {
				toast.success('Nomor SPM, tanggal SPM, dan nomor DRPP berhasil disimpan');
			}
		} catch (err) {
			if (!silent) {
				toast.error(err instanceof Error ? err.message : 'Gagal menyimpan data SPM & DRPP.');
			}
		} finally {
			if (!silent) savingFinanceMetaId = '';
		}
	}

	function buildSyncedCostsPayload(r, rawCosts) {
		const details = Array.isArray(rawCosts?.details) ? rawCosts.details : [];
		const primary = details[0] || {};
		let totalTicketGo = 0;
		let totalTicketBack = 0;
		let totalHotelDays = 0;
		let totalHotelAmount = 0;
		let totalTransport = 0;
		for (const d of details) {
			const isCar = d?.transportMode === 'Mobil';
			const addList = Array.isArray(d?.additionalCosts) ? d.additionalCosts : [];
			totalHotelDays += Number(d?.hotelDays || 0);
			totalHotelAmount += Number(d?.hotelDays || 0) * Number(d?.hotelRate || 0);
			if (!isCar) {
				totalTicketGo += Number(d?.ticketGo || 0);
				totalTicketBack += Number(d?.ticketBack || 0);
			}
			const isAtCost = d?.regionalTransportType === 'at_cost' || d?.regionalTransportType === 'add_cost';
			if (!isAtCost) {
				totalTransport += Number(d?.transportAmount || 0);
			}
			totalTransport += Number(d?.localTransportAmount || 0);
			for (const ac of addList) {
				if (ac?.name === 'Extend Penginapan') {
					totalHotelDays += Number(ac.hotelDays || 0);
					totalHotelAmount += Number(ac.hotelDays || 0) * Number(ac.hotelRate || 0);
				} else if (ac?.name === 'Extend Tiket' && !isCar) {
					totalTicketGo += Number(ac.ticketGo || 0) + Number(ac.amount || 0);
					totalTicketBack += Number(ac.ticketBack || 0);
				} else if (ac?.category === 'mobil' && isCar) {
					totalTransport += Number(ac.amount || 0);
				} else if (isAtCost) {
					totalTransport += Number(ac.amount || 0);
				}
			}
		}
		return {
			...rawCosts,
			dailyAllowanceDays: getTotalDays(r),
			dailyAllowanceRate: Number(rawCosts?.dailyAllowanceRate || 0) || getSbmRate(r),
			transportMode: primary.transportMode || rawCosts?.transportMode || '',
			ticketGo: totalTicketGo,
			ticketBack: totalTicketBack,
			hotelDays: totalHotelDays,
			hotelRate: totalHotelDays > 0 ? Math.round(totalHotelAmount / totalHotelDays) : 0,
			transportAmount: totalTransport,
			additionalCosts: primary.additionalCosts || rawCosts?.additionalCosts || []
		};
	}

	async function saveDraftRincian() {
		const editableRecords = recordsList.filter((r) => canEditEmployeeRincian(r));
		if (!editableRecords.length) {
			toast.error('Tidak ada data rincian biaya yang dapat Anda ubah.');
			return;
		}

		startLoading();
		try {
			const updates = editableRecords.map((r) => {
				const local = localCosts[r.id];
				const costsToSave = buildSyncedCostsPayload(r, local.costs);
				costsToSave.lastDraftSavedAt = new Date().toISOString();

				return {
					id: r.id,
					data: {
						costs: costsToSave,
						totalCost: local.totalCost
					}
				};
			});
			await updateMultipleRecords(updates);
			await Promise.all(editableRecords.map((r) => saveFinanceMetaForRecord(r, true)));

			toast.success('Draf Rincian Biaya & SPM/DRPP berhasil disimpan.');
		} catch (error) {
			toast.error('Gagal menyimpan draf rincian biaya. Silakan coba lagi.');
			console.error('Save draft costs error:', error);
		} finally {
			stopLoading();
		}
	}

	async function submitRincian() {
		const editableRecords = recordsList.filter((r) => canEditEmployeeRincian(r));
		if (!editableRecords.length) {
			toast.error('Tidak ada data rincian biaya yang dapat Anda ubah.');
			return;
		}

		startLoading();
		try {
			const updates = editableRecords.map((r) => {
				const local = localCosts[r.id];
				const costsToSave = buildSyncedCostsPayload(r, local.costs);
				const preserveStatus = r.status === 'Approved' || r.paymentStatus === 'Paid' ? r.status : 'Submitted';

				return {
					id: r.id,
					data: {
						costs: costsToSave,
						totalCost: local.totalCost,
						status: preserveStatus
					}
				};
			});
			await updateMultipleRecords(updates);
			await Promise.all(editableRecords.map((r) => saveFinanceMetaForRecord(r, true)));
			await loadRecords(spd);
			clearStores();
			toast.success('Rincian biaya dan data SPM/DRPP berhasil dikirim');
			goto(
				(record?.type || '').trim().toLowerCase() === 'luar_negeri'
					? '/dashboard/luar-negeri/laporan'
					: '/dashboard/laporan'
			);
		} catch (error) {
			toast.error('Gagal menyimpan rincian biaya. Silakan coba lagi.');
			console.error('Submit costs error:', error);
		} finally {
			stopLoading();
		}
	}
</script>

<div class="w-full pb-20 space-y-6">
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
		<div>
			<h2 class="text-2xl sm:text-3xl font-bold tracking-tight text-slate-900">
				Form {currentTab === 'laporan' ? 'Laporan Kegiatan' : 'Rincian Biaya'}
			</h2>
			<p class="text-sm sm:text-base text-slate-500">
				{currentTab === 'laporan'
					? 'Isi detail laporan dan unggah dokumentasi kegiatan perjalanan dinas.'
					: 'Isi rincian biaya perjalanan untuk masing-masing petugas'}
			</p>
		</div>
		<Button
			variant="outline"
			class="w-full sm:w-auto border-slate-200 text-slate-600 hover:text-slate-900"
			on:click={() =>
				goto(
					(record?.type || '').trim().toLowerCase() === 'luar_negeri'
						? '/dashboard/luar-negeri/laporan'
						: '/dashboard/laporan'
				)}
		>
			<svg
				xmlns="http://www.w3.org/2000/svg"
				class="h-4 w-4 mr-2"
				fill="none"
				viewBox="0 0 24 24"
				stroke="currentColor"
			>
				<path
					stroke-linecap="round"
					stroke-linejoin="round"
					stroke-width="2"
					d="M10 19l-7-7m0 0l7-7m-7 7h18"
				/>
			</svg>
			Kembali
		</Button>
	</div>

	<!-- Tab Navigation & Document Actions -->
	<div
		class="rounded-xl border border-slate-200 bg-white p-3 shadow-xs flex flex-col lg:flex-row lg:items-center lg:justify-between gap-3"
	>
		<!-- Segmented Navigation Tabs -->
		<div
			class="inline-flex items-center gap-1 p-1 bg-slate-100 rounded-lg border border-slate-200/80 w-full sm:w-fit shrink-0"
		>
			<a
				href="?tab=laporan"
				class={cn(
					'flex-1 sm:flex-none px-4 py-2 rounded-md text-xs sm:text-sm font-semibold transition-colors inline-flex items-center justify-center gap-2 whitespace-nowrap',
					currentTab === 'laporan'
						? 'bg-white text-blue-600 shadow-xs ring-1 ring-slate-200/80'
						: 'text-slate-600 hover:text-slate-900'
				)}
			>
				<svg
					xmlns="http://www.w3.org/2000/svg"
					class="h-4 w-4 shrink-0"
					fill="none"
					viewBox="0 0 24 24"
					stroke="currentColor"
				>
					<path
						stroke-linecap="round"
						stroke-linejoin="round"
						stroke-width="2"
						d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z"
					/>
				</svg>
				<span>Laporan Kegiatan</span>
			</a>
			<a
				href="?tab=rincian"
				class={cn(
					'flex-1 sm:flex-none px-4 py-2 rounded-md text-xs sm:text-sm font-semibold transition-colors inline-flex items-center justify-center gap-2 whitespace-nowrap',
					currentTab === 'rincian'
						? 'bg-white text-[#1B2856] shadow-xs ring-1 ring-slate-200/80'
						: 'text-slate-600 hover:text-slate-900'
				)}
			>
				<svg
					xmlns="http://www.w3.org/2000/svg"
					class="h-4 w-4 shrink-0"
					fill="none"
					viewBox="0 0 24 24"
					stroke="currentColor"
				>
					<path
						stroke-linecap="round"
						stroke-linejoin="round"
						stroke-width="2"
						d="M12 8c-1.657 0-3 .895-3 2s1.343 2 3 2 3 .895 3 2-1.343 2-3 2m0-8c1.11 0 2.08.402 2.599 1M12 8V7m0 1v8m0 0v1m0-1c-1.11 0-2.08-.402-2.599-1M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
					/>
				</svg>
				<span>Rincian Biaya</span>
			</a>
		</div>

        <!-- Document Print & Export Actions -->
        {#if record}
            <div class="flex flex-wrap items-center gap-2">
                <a
                    href={`/print?type=laporan&id=${record.id}&spd=${encodeURIComponent(record.spd)}`}
                    target="_blank"
                    class="inline-flex items-center justify-center gap-1.5 h-9 px-3 rounded-lg bg-white border border-slate-200 text-slate-700 hover:bg-blue-50 hover:border-blue-200 hover:text-blue-700 font-semibold text-xs transition-colors whitespace-nowrap"
                >
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5 text-blue-600 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 17h2a2 2 0 002-2v-4a2 2 0 00-2-2H5a2 2 0 00-2 2v4a2 2 0 002 2h2m2 4h6a2 2 0 002-2v-4a2 2 0 00-2-2H9a2 2 0 00-2 2v4a2 2 0 002 2zm8-12V5a2 2 0 00-2-2H9a2 2 0 00-2 2v4h10z" />
                    </svg>
                    <span>Cetak Laporan</span>
                </a>
                <div class="hidden sm:block h-5 w-px bg-slate-200 mx-0.5"></div>
                <a
                    href={`/api/v1/records/${record.id}/surat-tugas-docx`}
                    target="_blank"
                    title="Unduh DOCX Surat Tugas (Tata Naskah Kemnaker 2026)"
                    class="inline-flex items-center justify-center gap-1.5 h-9 px-3 rounded-lg bg-indigo-50/70 border border-indigo-200 text-[#1B2856] hover:bg-indigo-100 font-semibold text-xs transition-colors whitespace-nowrap"
                >
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5 text-[#1B2856] shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
                    </svg>
                    <span>ST (.docx)</span>
                </a>
                <a
                    href={`/api/v1/records/${record.id}/surat-tugas-stream`}
                    target="_blank"
                    title="Cetak / Unduh PDF Surat Tugas"
                    class="inline-flex items-center justify-center gap-1.5 h-9 px-3 rounded-lg bg-emerald-50 border border-emerald-200 text-emerald-700 hover:bg-emerald-100 font-semibold text-xs transition-colors whitespace-nowrap"
                >
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5 text-emerald-600 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 10v6m0 0l-3-3m3 3l3-3m2 8H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
                    </svg>
                    <span>ST (.pdf)</span>
                </a>
            </div>
        {/if}
    </div>

	{#if record && tripChecklist && (tripChecklist.missingSteps.length > 0 || tripChecklist.missingFiles.length > 0)}
		<div
			class="rounded-xl border {tripChecklist.isTripEnded
				? 'border-amber-300 bg-amber-50/70'
				: 'border-slate-200 bg-white'} p-4 sm:p-5 shadow-sm"
		>
			<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 mb-3">
				<div>
					<h3
						class="text-sm font-bold {tripChecklist.isTripEnded
							? 'text-amber-900'
							: 'text-slate-900'}"
					>
						{tripChecklist.isTripEnded
							? 'Perhatian: Perjadin Telah Selesai — Lengkapi Berkas & Tahapan Berikut'
							: 'Status Kelengkapan Berkas & Tahapan'}
					</h3>
					<p
						class="text-xs {tripChecklist.isTripEnded ? 'text-amber-700' : 'text-slate-500'} mt-0.5"
					>
						Progres kelengkapan saat ini: {tripChecklist.completedCount} dari {tripChecklist.totalCount}
						item ({tripChecklist.percent}%).
					</p>
				</div>
				<span
					class="inline-flex items-center self-start px-2.5 py-1 rounded-md text-xs font-semibold {tripChecklist.isTripEnded
						? 'bg-amber-200/70 text-amber-900'
						: 'bg-slate-100 text-slate-700'}"
				>
					{tripChecklist.percent}% Lengkap
				</span>
			</div>
			<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-2">
				{#each tripChecklist.items as item}
					<div
						class="flex items-start gap-2 rounded-lg border px-3 py-2 text-xs {item.done
							? 'border-emerald-200 bg-emerald-50/50 text-emerald-800'
							: 'border-amber-200 bg-white text-slate-700'}"
					>
						<span class="mt-0.5 font-bold">{item.done ? '✓' : '!'}</span>
						<div>
							<div class="font-semibold">{item.label}</div>
							<div class="text-[11px] opacity-80">{item.detail}</div>
						</div>
					</div>
				{/each}
			</div>
		</div>
	{/if}

	{#if !record}
		<!-- Prevent error flash on first load by showing skeleton if records are empty and likely fetching -->
		{#if $isFetchingRecords || initialLoad}
			<div
				class="bg-white rounded-xl shadow-xs border border-[#E4DCCE] p-6 md:p-8 space-y-8"
				role="status"
				aria-label="Memuat data laporan"
			>
				<div class="flex flex-col gap-3">
					<div class="h-7 skeleton-shimmer rounded-md w-1/3"></div>
					<div class="h-4 skeleton-shimmer rounded w-1/4"></div>
				</div>
				<div class="grid grid-cols-1 md:grid-cols-2 gap-8">
					<div class="space-y-4">
						<div class="h-10 skeleton-shimmer rounded-lg"></div>
						<div class="h-32 skeleton-shimmer rounded-xl"></div>
					</div>
					<div class="space-y-4">
						<div class="h-10 skeleton-shimmer rounded-lg"></div>
						<div class="h-32 skeleton-shimmer rounded-xl"></div>
					</div>
				</div>
			</div>
		{:else}
			<div
				class="flex flex-col items-center justify-center p-12 text-center border-2 border-dashed border-red-200 rounded-xl bg-red-50"
			>
				<svg
					xmlns="http://www.w3.org/2000/svg"
					class="h-12 w-12 text-red-400 mb-4"
					fill="none"
					viewBox="0 0 24 24"
					stroke="currentColor"
				>
					<path
						stroke-linecap="round"
						stroke-linejoin="round"
						stroke-width="2"
						d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z"
					/>
				</svg>
				<h3 class="text-lg font-medium text-red-800">Data Tidak Ditemukan</h3>
				<p class="text-red-600/80 max-w-sm mt-1">
					Surat Perjalanan Dinas dengan nomor <b>{decodeURIComponent(spd)}</b> tidak ditemukan atau Anda
					tidak memiliki akses.
				</p>
			</div>
		{/if}
	{:else}
		<!-- Header Info -->
		{#if currentTab === 'laporan'}
			<div class="bg-white rounded-xl shadow-sm border border-slate-200 overflow-hidden mb-8">
				<div class="p-4 sm:p-6 border-b border-slate-100">
					<div class="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-8">
						<!-- Left: SPD Summary -->
						<div class="flex flex-col justify-between gap-4 bg-slate-50/50 rounded-2xl p-5 border border-slate-200/60">
							<div class="flex items-start gap-4">
								<div
									class="p-3 bg-blue-50 text-blue-600 rounded-xl shrink-0 border border-blue-100"
								>
									<svg
										xmlns="http://www.w3.org/2000/svg"
										class="h-6 w-6"
										fill="none"
										viewBox="0 0 24 24"
										stroke="currentColor"
									>
										<path
											stroke-linecap="round"
											stroke-linejoin="round"
											stroke-width="2"
											d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z"
										/>
									</svg>
								</div>
								<div class="min-w-0 flex-1">
									<h3 class="text-xs font-bold text-slate-400 mb-1">
										ID SPJ
									</h3>
									<div class="text-xl font-mono font-bold tracking-widest text-slate-800">
										{record.spd}
									</div>
									<p class="text-xs text-slate-500 mt-1">
										Unggah berkas SPPD &amp; Surat Tugas pada masing-masing kartu pegawai di bawah.
									</p>
								</div>
							</div>

							<div class="flex flex-wrap items-center gap-2 pt-3 border-t border-slate-200/70">
								<span
									class="inline-flex items-center gap-1.5 rounded-lg border px-2.5 py-1 text-xs font-semibold {sppdUploadedCount === orderedRincianRecords.length && orderedRincianRecords.length > 0
										? 'border-emerald-200 bg-emerald-50 text-emerald-700'
										: 'border-amber-200 bg-amber-50 text-amber-800'}"
								>
									SPPD: {sppdUploadedCount}/{orderedRincianRecords.length} Pegawai
								</span>
								<span
									class="inline-flex items-center gap-1.5 rounded-lg border px-2.5 py-1 text-xs font-semibold {stUploadedCount === orderedRincianRecords.length && orderedRincianRecords.length > 0
										? 'border-emerald-200 bg-emerald-50 text-emerald-700'
										: 'border-amber-200 bg-amber-50 text-amber-800'}"
								>
									Surat Tugas: {stUploadedCount}/{orderedRincianRecords.length} Pegawai
								</span>
							</div>
						</div>

						<!-- Right: Location & Date -->
						<div
							class="bg-slate-50/50 rounded-2xl p-5 border border-slate-200/60 flex flex-col justify-center space-y-5 relative overflow-hidden"
						>
							<div
								class="absolute top-0 right-0 w-32 h-32 bg-blue-50 rounded-full blur-3xl -mr-16 -mt-16 opacity-50"
							></div>

							<div class="flex items-start gap-4 relative z-10">
								<div
									class="p-2 bg-white rounded-lg shadow-sm text-red-500 border border-slate-100 shrink-0"
								>
									<svg
										xmlns="http://www.w3.org/2000/svg"
										class="h-5 w-5"
										fill="none"
										viewBox="0 0 24 24"
										stroke="currentColor"
									>
										<path
											stroke-linecap="round"
											stroke-linejoin="round"
											stroke-width="2"
											d="M17.657 16.657L13.414 20.9a1.998 1.998 0 01-2.827 0l-4.244-4.243a8 8 0 1111.314 0z"
										/>
										<path
											stroke-linecap="round"
											stroke-linejoin="round"
											stroke-width="2"
											d="M15 11a3 3 0 11-6 0 3 3 0 016 0z"
										/>
									</svg>
								</div>
								<div>
									<span
										class="block text-xs font-bold text-slate-400 mb-1"
									>
										Lokasi Tujuan
									</span>
									{#each getLocations(record) as loc}
										<div class="font-bold text-lg text-slate-800 leading-snug mb-1 last:mb-0">
											{loc.location ? toTitleCase(loc.location) + ', ' : ''}{toTitleCase(
												loc.province
											)}
										</div>
									{/each}
								</div>
							</div>

							<div class="flex items-start gap-4 pt-4 border-t border-slate-200 relative z-10">
								<div
									class="p-2 bg-white rounded-lg shadow-sm text-indigo-500 border border-slate-100 shrink-0"
								>
									<svg
										xmlns="http://www.w3.org/2000/svg"
										class="h-5 w-5"
										fill="none"
										viewBox="0 0 24 24"
										stroke="currentColor"
									>
										<path
											stroke-linecap="round"
											stroke-linejoin="round"
											stroke-width="2"
											d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z"
										/>
									</svg>
								</div>
								<div>
									<span
										class="block text-xs font-bold text-slate-400 mb-1"
									>
										Periode Perjalanan
									</span>
									<div class="font-medium text-slate-700 text-sm">
										<span class="font-semibold text-slate-900">
											{new Date(record.startDate).toLocaleDateString('id-ID', {
												day: '2-digit',
												month: 'long',
												year: 'numeric'
											})}
										</span>
										<span class="text-slate-400 mx-1.5">s/d</span>
										<span class="font-semibold text-slate-900">
											{new Date(record.endDate).toLocaleDateString('id-ID', {
												day: '2-digit',
												month: 'long',
												year: 'numeric'
											})}
										</span>
									</div>
								</div>
							</div>
						</div>
					</div>

					<!-- Divider -->
					<div class="border-t border-slate-100 mb-6"></div>

					<!-- Employee List with Per-Employee Surat Tugas & SPPD Upload -->
					<div>
						<div class="flex flex-wrap items-center justify-between gap-2 mb-4">
							<h4 class="text-sm font-bold text-slate-800 flex items-center gap-2">
								<div class="w-1 h-5 bg-blue-500 rounded-full"></div>
								Daftar Pegawai &amp; Berkas ST / SPPD ({orderedRincianRecords.length})
							</h4>
							<p class="text-xs text-slate-500">
								Setiap pegawai mengunggah SPPD &amp; Surat Tugas pada kartu bertanda <strong class="text-blue-700">Akun Saya</strong>.
							</p>
						</div>

						<div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
							{#each orderedRincianRecords as emp (emp.id)}
								{@const isEmpPimpinan = isPimpinanRecord(emp)}
								{@const isEmpSelf = isEmployeeSelf(emp)}
								{@const canEditDocs = canEditEmployeeDocs(emp)}
								{@const docState = empDocs[emp.id] || {
									suratTugasNumber: emp.suratTugasNumber || '',
									suratTugasDate: formatDateInputValue(emp.suratTugasDate),
									sppdFile: null,
									suratTugasFile: null,
									saving: false,
									dirty: false
								}}
								{@const userRoleLower = ($userStore?.role || '').toLowerCase()}
								{@const showPendampingHelperBadge =
									isEmpPimpinan &&
									!isEmpSelf &&
									canEditDocs &&
									userRoleLower !== 'super_admin' &&
									userRoleLower !== 'tim_keuangan'}
								{@const stFromPengajuan = Boolean(
									docState.suratTugasFile &&
										(docState.suratTugasFile?.source === 'pengajuan' ||
											(emp.suratTugasPath && docState.suratTugasFile?.path === emp.suratTugasPath))
								)}
								<div
									class="flex flex-col gap-4 p-4 rounded-xl border transition-colors bg-white shadow-sm {isEmpSelf
										? 'border-blue-400 ring-2 ring-blue-100 bg-blue-50/20'
										: isEmpPimpinan
											? 'border-indigo-200 bg-indigo-50/15'
											: 'border-slate-200'}"
								>
									<!-- Card Header -->
									<div class="flex items-start justify-between gap-3">
										<div class="flex items-center gap-3 min-w-0">
											<div
												class="w-10 h-10 rounded-full font-bold flex items-center justify-center border shadow-sm shrink-0 {isEmpSelf
													? 'bg-[#1B2856] text-white border-[#1B2856]'
													: isEmpPimpinan
														? 'bg-[#1B2856] text-white border-[#1B2856]'
														: 'bg-slate-100 text-slate-600 border-slate-200'}"
											>
												{getInitials(emp.employee?.name || '-')}
											</div>
											<div class="min-w-0">
												<div class="text-sm font-bold text-slate-900 truncate leading-tight mb-1">
													{emp.employee?.name || '-'}
												</div>
												<div class="text-xs text-slate-500 flex items-center gap-1.5 flex-wrap">
													<span
														class="px-2 py-0.5 rounded text-[10px] font-semibold border {isEmpPimpinan
															? 'bg-blue-50 text-[#1B2856] border-blue-200'
															: 'bg-slate-50 text-slate-600 border-slate-200'}"
													>
														{isEmpPimpinan ? 'Pimpinan' : 'Staf / Pendamping'}
													</span>
													<span
														class="bg-slate-50 px-2 py-0.5 rounded text-[10px] font-mono font-medium text-slate-600 border border-slate-200"
													>
														SPD {String(emp.sequenceNumber || 0).padStart(3, '0')}
													</span>
													{#if isEmpSelf}
														<span
															class="inline-flex items-center px-2 py-0.5 rounded text-[10px] font-bold bg-[#1B2856] text-white shadow-xs"
														>
															Akun Saya
														</span>
													{:else if showPendampingHelperBadge}
														<span
															class="inline-flex items-center px-2 py-0.5 rounded text-[10px] font-semibold bg-indigo-50 text-[#1B2856] border border-indigo-200"
														>
															Dapat dilengkapi pendamping
														</span>
													{:else if !canEditDocs}
														<span
															class="inline-flex items-center gap-1 px-2 py-0.5 rounded text-[10px] font-semibold bg-slate-100 text-slate-500 border border-slate-200"
														>
															<svg xmlns="http://www.w3.org/2000/svg" class="h-2.5 w-2.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
																<path stroke-linecap="round" stroke-linejoin="round" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z" />
															</svg>
															Hanya Lihat
														</span>
													{/if}
												</div>
											</div>
										</div>

										<!-- Per-employee ST export buttons -->
										<div class="flex items-center gap-1.5 shrink-0">
											<a
												href={`/api/v1/records/${emp.id}/surat-tugas-docx`}
												target="_blank"
												title="Unduh ST (.docx)"
												class="inline-flex items-center px-2 py-1 rounded-md border border-indigo-200 bg-indigo-50/70 text-[10px] font-semibold text-[#1B2856] hover:bg-indigo-100 transition-colors"
											>
												ST .docx
											</a>
											<a
												href={`/api/v1/records/${emp.id}/surat-tugas-stream`}
												target="_blank"
												title="Cetak / Unduh ST (.pdf)"
												class="inline-flex items-center px-2 py-1 rounded-md border border-emerald-200 bg-emerald-50 text-[10px] font-semibold text-emerald-700 hover:bg-emerald-100 transition-colors"
											>
												ST .pdf
											</a>
										</div>
									</div>

									<!-- Nomor & Tanggal Surat Tugas per Pegawai -->
									<div class="grid grid-cols-1 sm:grid-cols-2 gap-3 pt-3 border-t border-slate-100">
										<div>
											<div class="flex justify-between items-center mb-1">
												<span class="text-[11px] font-semibold text-slate-500">Nomor Surat Tugas</span>
												{#if canEditDocs && docState.suratTugasNumber && !docState.suratTugasNumber.includes('/UM.06.02/')}
													<button
														type="button"
														class="text-[10px] text-blue-600 hover:underline font-semibold"
														on:click={() => {
															const formatted = formatSuratTugasKemnaker(
																docState.suratTugasNumber,
																docState.suratTugasDate || emp.startDate
															);
															updateEmpDocField(emp.id, {
																suratTugasNumber: formatted,
																dirty: true
															});
														}}
													>
														Format 2026
													</button>
												{/if}
											</div>
											{#if canEditDocs}
												<input
													type="text"
													value={docState.suratTugasNumber}
													on:input={(e) =>
														updateEmpDocField(emp.id, {
															suratTugasNumber: e.currentTarget.value,
															dirty: true
														})}
													on:blur={() => {
														const cur = (empDocs[emp.id]?.suratTugasNumber || '').trim();
														if (cur && /^\d+$/.test(cur)) {
															updateEmpDocField(emp.id, {
																suratTugasNumber: formatSuratTugasKemnaker(
																	cur,
																	empDocs[emp.id]?.suratTugasDate || emp.startDate
																),
																dirty: true
															});
														}
													}}
													placeholder="Cth: 45 atau 1/ 45 /UM.06.02/XI/2026"
													class="font-mono text-xs text-slate-800 bg-white px-2.5 py-1.5 rounded-lg border border-slate-200 focus:ring-2 focus:ring-blue-100 focus:border-blue-400 outline-none w-full"
												/>
											{:else}
												<div class="text-xs font-mono text-slate-700 bg-slate-50 px-2.5 py-1.5 rounded-lg border border-slate-100 truncate">
													{docState.suratTugasNumber || emp.suratTugasNumber || '-'}
												</div>
											{/if}
										</div>

										<div>
											<span class="block text-[11px] font-semibold text-slate-500 mb-1">Tanggal Surat Tugas</span>
											{#if canEditDocs}
												<div class="flex items-center gap-2">
													<input
														type="date"
														value={docState.suratTugasDate}
														on:change={(e) =>
															updateEmpDocField(emp.id, {
																suratTugasDate: e.currentTarget.value,
																dirty: true
															})}
														class="text-xs font-semibold text-slate-800 bg-white px-2.5 py-1.5 rounded-lg border border-slate-200 focus:ring-2 focus:ring-blue-100 focus:border-blue-400 outline-none flex-1 min-w-0"
													/>
													{#if docState.dirty}
														<button
															type="button"
															disabled={docState.saving}
															on:click={() => saveEmployeeDocs(emp)}
															class="px-2.5 py-1.5 rounded-lg bg-[#1B2856] hover:bg-[#131D42] text-white text-[11px] font-semibold shrink-0 disabled:opacity-50"
														>
															{docState.saving ? '...' : 'Simpan ST'}
														</button>
													{/if}
												</div>
											{:else}
												<div class="text-xs font-medium text-slate-700 bg-slate-50 px-2.5 py-1.5 rounded-lg border border-slate-100">
													{docState.suratTugasDate
														? new Date(docState.suratTugasDate).toLocaleDateString('id-ID', {
																day: '2-digit',
																month: 'short',
																year: 'numeric'
															})
														: '-'}
												</div>
											{/if}
										</div>
									</div>

									<!-- Upload SPPD & Surat Tugas per Pegawai -->
									<div class="grid grid-cols-1 sm:grid-cols-2 gap-3 pt-2">
										<!-- Slot SPPD -->
										<div class="space-y-1">
											<span class="block text-[11px] font-semibold text-slate-500">Berkas SPPD (PDF/Gambar)</span>
											{#if docState.sppdFile}
												<div class="flex items-center justify-between gap-2 p-2.5 border border-emerald-200 rounded-lg bg-emerald-50/40">
													<div class="flex items-center gap-2 min-w-0 flex-1">
														<div class="w-7 h-7 rounded bg-blue-100 flex items-center justify-center shrink-0">
															<svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5 text-blue-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
																<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
															</svg>
														</div>
														<p class="text-xs font-medium text-slate-700 truncate" title={docState.sppdFile.name}>
															{docState.sppdFile.name}
														</p>
													</div>
													<div class="flex items-center gap-1 shrink-0">
														<button
															type="button"
															title="Lihat berkas SPPD"
															class="p-1.5 text-blue-600 hover:bg-blue-100 rounded-md transition-colors"
															on:click={() => openPreview(docState.sppdFile)}
														>
															<svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
																<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
																<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z" />
															</svg>
														</button>
														{#if canEditDocs}
															<button
																type="button"
																title="Hapus berkas SPPD"
																class="p-1.5 text-red-500 hover:bg-red-100 rounded-md transition-colors"
																on:click={() => removeEmpSppdFile(emp)}
															>
																<svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
																	<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
																</svg>
															</button>
														{/if}
													</div>
												</div>
											{:else if canEditDocs}
												<label class="flex items-center justify-center gap-2 p-2.5 border border-dashed border-slate-300 rounded-lg cursor-pointer hover:bg-blue-50/50 hover:border-blue-400 transition-colors text-xs font-semibold text-slate-600 hover:text-blue-700">
													<svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5 text-blue-600 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor">
														<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-8l-4-4m0 0L8 8m4-4v12" />
													</svg>
													Unggah SPPD
													<input
														type="file"
														accept="image/*,application/pdf"
														class="hidden"
														on:change={(e) => handleEmpSppdFileChange(emp, e)}
													/>
												</label>
											{:else}
												<div class="flex items-center justify-center p-2.5 border border-slate-200 rounded-lg bg-slate-50 text-[11px] text-slate-400">
													Belum diunggah
												</div>
											{/if}
										</div>

										<!-- Slot Surat Tugas -->
										<div class="space-y-1">
											<div class="flex items-center justify-between gap-2">
												<span class="block text-[11px] font-semibold text-slate-500">Berkas Surat Tugas (PDF/Gambar)</span>
												{#if stFromPengajuan}
													<span class="inline-flex items-center rounded px-1.5 py-0.5 text-[9px] font-bold bg-emerald-50 text-emerald-700 border border-emerald-200">
														Dari Pengajuan
													</span>
												{/if}
											</div>
											{#if docState.suratTugasFile}
												<div class="flex items-center justify-between gap-2 p-2.5 border border-emerald-200 rounded-lg bg-emerald-50/40">
													<div class="flex items-center gap-2 min-w-0 flex-1">
														<div class="w-7 h-7 rounded bg-emerald-100 flex items-center justify-center shrink-0">
															<svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5 text-emerald-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
																<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
															</svg>
														</div>
														<p class="text-xs font-medium text-slate-700 truncate" title={getDisplayName(docState.suratTugasFile.name)}>
															{getDisplayName(docState.suratTugasFile.name)}
														</p>
													</div>
													<div class="flex items-center gap-1 shrink-0">
														<button
															type="button"
															title="Lihat berkas Surat Tugas"
															class="p-1.5 text-blue-600 hover:bg-blue-100 rounded-md transition-colors"
															on:click={() => openPreview(docState.suratTugasFile)}
														>
															<svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
																<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
																<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z" />
															</svg>
														</button>
														{#if canEditDocs}
															<button
																type="button"
																title="Hapus berkas Surat Tugas"
																class="p-1.5 text-red-500 hover:bg-red-100 rounded-md transition-colors"
																on:click={() => removeEmpSuratTugasFile(emp)}
															>
																<svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
																	<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
																</svg>
															</button>
														{/if}
													</div>
												</div>
											{:else if canEditDocs}
												<label class="flex items-center justify-center gap-2 p-2.5 border border-dashed border-slate-300 rounded-lg cursor-pointer hover:bg-blue-50/50 hover:border-blue-400 transition-colors text-xs font-semibold text-slate-600 hover:text-blue-700">
													<svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5 text-blue-600 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor">
														<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-8l-4-4m0 0L8 8m4-4v12" />
													</svg>
													Unggah Surat Tugas
													<input
														type="file"
														accept="image/*,application/pdf"
														class="hidden"
														on:change={(e) => handleEmpSuratTugasFileChange(emp, e)}
													/>
												</label>
											{:else}
												<div class="flex items-center justify-center p-2.5 border border-slate-200 rounded-lg bg-slate-50 text-[11px] text-slate-400">
													Belum diunggah
												</div>
											{/if}
										</div>
									</div>
								</div>
							{/each}
						</div>
					</div>

					<div class="pt-6 mt-6 border-t border-slate-100 space-y-8">
						{#if !canEditLaporan && $userStore.role !== 'kasubag'}
							<div
								class="flex items-center gap-2.5 rounded-xl border border-slate-200 bg-slate-100/80 px-4 py-3 text-xs text-slate-600"
							>
								<svg
									xmlns="http://www.w3.org/2000/svg"
									class="h-4 w-4 text-slate-400 shrink-0"
									fill="none"
									viewBox="0 0 24 24"
									stroke="currentColor"
									stroke-width="2"
								>
									<path
										stroke-linecap="round"
										stroke-linejoin="round"
										d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z"
									/>
								</svg>
								<span>
									Mode <strong>Hanya Lihat</strong>. Akun staf hanya dapat mengedit laporan perjalanan dinas yang menugaskan Anda sendiri.
								</span>
							</div>
						{/if}

						<!-- Banner 1-klik untuk perjalanan lama yang mendampingi Pimpinan tapi belum punya record Pimpinan -->
						{#if hasStakeholderWithoutPimpinanRecord && canEditLaporan}
							<div class="rounded-xl border border-blue-200 bg-blue-50/70 p-4 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
								<div class="text-xs text-slate-700 space-y-0.5">
									<p class="font-bold text-[#1B2856]">
										Perjalanan ini mendampingi {stakeholderPimpinanName}
									</p>
									<p>
										Belum ada form terpisah untuk Laporan Pimpinan &amp; Rincian Biaya Pimpinan (+ Uang Representasi) pada SPD ini.
									</p>
								</div>
								<Button
									type="button"
									disabled={addingPimpinanRecord}
									on:click={attachPimpinanRecordToSpd}
									class="bg-[#1B2856] hover:bg-[#131D42] text-white text-xs px-4 py-2 shrink-0"
								>
									{addingPimpinanRecord ? 'Menambahkan...' : '+ Tambahkan Form Pimpinan'}
								</Button>
							</div>
						{/if}

						<!-- Switcher Laporan Terpisah (Pimpinan vs Staf / Pendamping) -->
						{#if hasSeparatePimpinan}
							{@const pimRec = pimpinanRecords[0]}
							{@const staffRec = staffRecords[0]}
							{@const pimCompleted = pimRec?.reportStatus === 'Completed'}
							{@const staffCompleted = staffRecords.length > 0 && staffRecords.every((r) => r.reportStatus === 'Completed')}
							<div class="rounded-xl border border-blue-200 bg-blue-50/40 p-4 space-y-3">
								<div class="flex flex-wrap items-center justify-between gap-2">
									<div>
										<h4 class="text-sm font-bold text-slate-900">
											Laporan Terpisah: Pimpinan &amp; Staf / Pendamping
										</h4>
										<p class="text-xs text-slate-600 mt-0.5">
											Isi laporan dan dokumentasi foto untuk <strong>Pimpinan</strong> dan <strong>Staf / Pendamping</strong> secara terpisah (staf dapat mengisi &amp; mengedit bersama).
										</p>
									</div>
									<a
										href="/print?type=laporan&spd={encodeURIComponent(spd)}&id={activeReportRecord?.id || ''}&format={activeReportScope === 'pimpinan' ? 'pimpinan' : 'pendamping'}"
										target="_blank"
										class="inline-flex items-center gap-1.5 rounded-lg border border-blue-200 bg-white px-3 py-1.5 text-xs font-semibold text-[#1B2856] hover:bg-blue-50 transition-colors"
									>
										Cetak {activeReportScope === 'pimpinan' ? 'Laporan Pimpinan' : 'Laporan Staf'}
									</a>
								</div>
								<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
									<button
										type="button"
										on:click={() => switchReportScope('pimpinan')}
										class="flex items-center justify-between gap-3 rounded-xl border-2 px-4 py-3 text-left transition-colors cursor-pointer {activeReportScope === 'pimpinan'
											? 'border-[#1B2856] bg-white shadow-xs'
											: 'border-slate-200 bg-white/70 hover:border-slate-300'}"
									>
										<div class="min-w-0">
											<div class="flex items-center gap-2">
												<span class="text-xs font-bold text-slate-900">Laporan Pimpinan</span>
												<span class="rounded-full px-2 py-0.5 text-[10px] font-semibold {pimCompleted ? 'bg-emerald-50 text-emerald-700 border border-emerald-200' : 'bg-amber-50 text-amber-700 border border-amber-200'}">
													{pimCompleted ? 'Selesai' : pimRec?.reportStatus === 'Draft' ? 'Draf' : 'Belum diisi'}
												</span>
											</div>
											<p class="text-[11px] text-slate-500 truncate mt-0.5">
												{pimRec?.employee?.name || 'Pimpinan'}
											</p>
										</div>
									</button>

									{#if staffRecords.length > 0}
										<button
											type="button"
											on:click={() => switchReportScope('staff')}
											class="flex items-center justify-between gap-3 rounded-xl border-2 px-4 py-3 text-left transition-colors cursor-pointer {activeReportScope === 'staff'
												? 'border-[#1B2856] bg-white shadow-xs'
												: 'border-slate-200 bg-white/70 hover:border-slate-300'}"
										>
											<div class="min-w-0">
												<div class="flex items-center gap-2">
													<span class="text-xs font-bold text-slate-900">Laporan Staf / Pendamping</span>
													<span class="rounded-full px-2 py-0.5 text-[10px] font-semibold {staffCompleted ? 'bg-emerald-50 text-emerald-700 border border-emerald-200' : 'bg-amber-50 text-amber-700 border border-amber-200'}">
														{staffCompleted ? 'Selesai' : staffRec?.reportStatus === 'Draft' ? 'Draf' : 'Belum diisi'}
													</span>
												</div>
												<p class="text-[11px] text-slate-500 truncate mt-0.5">
													{staffRecords.length} Staf ({staffRecords.map((r) => r.employee?.name).filter(Boolean).join(', ')})
												</p>
											</div>
										</button>
									{/if}
								</div>
							</div>
						{/if}

						<!-- Report Text Section -->
						<div class="space-y-3">
							<div class="flex flex-wrap justify-between items-center gap-2 border-b border-slate-100 pb-3">
								<div class="flex flex-wrap items-center gap-2.5">
									<Label class="text-lg font-bold text-slate-800">
										{hasSeparatePimpinan
											? activeReportScope === 'pimpinan'
												? 'Isi Laporan Kegiatan — Pimpinan'
												: 'Isi Laporan Kegiatan — Staf / Pendamping'
											: 'Isi Laporan Kegiatan'}
									</Label>
									<span class="inline-flex items-center rounded-full bg-blue-50 border border-blue-200 px-2.5 py-0.5 text-[11px] font-semibold text-blue-700">
										Diisi &amp; diedit bersama tim
									</span>
								</div>
								<span
									class="text-xs text-slate-600 font-semibold px-2.5 py-1 bg-slate-50 rounded-full border border-slate-200 tabular-nums"
								>
									{countReportWords(reportText)} Kata
								</span>
							</div>
							<WordEditor
								bind:value={reportText}
								placeholder="Tulis hasil pelaksanaan kegiatan perjalanan dinas di sini..."
								disabled={!canEditLaporan}
							/>
						</div>

						<!-- File Upload Section -->
						<div class="space-y-4 pt-4 border-t border-slate-100">
							<div class="flex justify-between items-center border-b border-slate-100 pb-3">
								<Label class="text-lg font-bold text-slate-800">Dokumentasi Kegiatan</Label>

								<span class="text-xs text-slate-400">Maks. 6 Berkas (JPG/PDF), Maks. 10 MB</span>
							</div>

							{#if canEditLaporan}
								<label
									class="flex flex-col items-center justify-center w-full h-32 border-2 border-dashed rounded-xl cursor-pointer transition-colors group relative
                                    {isDragging
										? 'border-blue-500 bg-blue-50'
										: 'border-slate-300 bg-slate-50 hover:bg-slate-100 hover:border-blue-400'}"
									on:dragover={handleDragOver}
									on:dragleave={handleDragLeave}
									on:drop={handleDrop}
								>
									<div
										class="flex flex-col items-center justify-center pt-5 pb-6 pointer-events-none"
									>
										<svg
											xmlns="http://www.w3.org/2000/svg"
											class="w-8 h-8 mb-3 text-slate-400 group-hover:text-blue-500 transition-colors"
											fill="none"
											viewBox="0 0 24 24"
											stroke="currentColor"
										>
											<path
												stroke-linecap="round"
												stroke-linejoin="round"
												stroke-width="2"
												d="M7 16a4 4 0 01-.88-7.903A5 5 0 1115.9 6L16 6a5 5 0 011 9.9M15 13l-3-3m0 0l-3 3m3-3v12"
											/>
										</svg>
										<p class="mb-1 text-sm text-slate-500">
											<span class="font-semibold text-blue-600">Klik untuk unggah</span> atau seret berkas
											ke sini
										</p>
										<p class="text-xs text-slate-400">PNG, JPG (Maks. 10 MB)</p>
									</div>
									{#if isDragging}
										<div
											class="absolute inset-0 flex items-center justify-center bg-blue-50/90 rounded-xl pointer-events-none"
										>
											<p class="text-blue-600 font-bold text-lg animate-pulse">
												Lepaskan berkas di sini
											</p>
										</div>
									{/if}
									<input type="file" multiple class="hidden" on:change={handleFileChange} />
								</label>
							{:else}
								<div
									class="flex flex-col items-center justify-center w-full h-32 border-2 border-dashed rounded-xl border-slate-200 bg-slate-50/50"
								>
									<svg
										xmlns="http://www.w3.org/2000/svg"
										class="w-7 h-7 mb-2 text-slate-300"
										fill="none"
										viewBox="0 0 24 24"
										stroke="currentColor"
									>
										<path
											stroke-linecap="round"
											stroke-linejoin="round"
											stroke-width="2"
											d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z"
										/>
									</svg>
									<p class="text-xs text-slate-400 font-medium">
										Unggah dokumentasi hanya dapat dilakukan oleh Petugas Protokol
									</p>
								</div>
							{/if}

							{#if uploadedFiles.length > 0}
								<div class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 gap-4 mt-6">
									{#each uploadedFiles as file, i}
										<div
											class="group relative aspect-square bg-slate-100 rounded-lg overflow-hidden border border-slate-200 shadow-sm cursor-pointer"
											on:click={() => openPreview(file)}
										>
											{#if file.type.startsWith('image/')}
												<img
													decoding="async"
													src={file.thumbnailUrl || file.blobUrl}
													alt="Preview"
													class="object-cover w-full h-full"
												/>
											{:else if file.type === 'application/pdf'}
												<div
													class="flex flex-col items-center justify-center h-full text-red-500 bg-red-50 p-4 text-center group-hover:bg-red-100 transition-colors"
												>
													<svg
														xmlns="http://www.w3.org/2000/svg"
														class="h-10 w-10 mb-2"
														fill="none"
														viewBox="0 0 24 24"
														stroke="currentColor"
													>
														<path
															stroke-linecap="round"
															stroke-linejoin="round"
															stroke-width="1.5"
															d="M7 21h10a2 2 0 002-2V9.414a1 1 0 00-.293-.707l-5.414-5.414A1 1 0 0012.586 3H7a2 2 0 00-2 2v14a2 2 0 002 2z"
														/>
													</svg>
													<span class="text-[10px] font-bold  text-red-700">
														Dokumen PDF
													</span>
													<span class="text-[9px] truncate w-full mt-1 text-red-600/70">
														{file.name}
													</span>
												</div>
											{:else if file.type === 'application/vnd.openxmlformats-officedocument.wordprocessingml.document'}
												<div
													class="flex flex-col items-center justify-center h-full text-blue-600 bg-blue-50 p-4 text-center group-hover:bg-blue-100 transition-colors"
												>
													<svg
														xmlns="http://www.w3.org/2000/svg"
														class="h-10 w-10 mb-2"
														fill="none"
														viewBox="0 0 24 24"
														stroke="currentColor"
													>
														<path
															stroke-linecap="round"
															stroke-linejoin="round"
															stroke-width="1.5"
															d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z"
														/>
													</svg>
													<span
														class="text-[10px] font-bold  text-blue-700"
													>
														Dokumen Word
													</span>
													<span class="text-[9px] truncate w-full mt-1 text-blue-600/70">
														{file.name}
													</span>
												</div>
											{:else}
												<div
													class="flex flex-col items-center justify-center h-full text-slate-400 p-4 text-center"
												>
													<svg
														xmlns="http://www.w3.org/2000/svg"
														class="h-8 w-8 mb-2"
														fill="none"
														viewBox="0 0 24 24"
														stroke="currentColor"
													>
														<path
															stroke-linecap="round"
															stroke-linejoin="round"
															stroke-width="2"
															d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z"
														/>
													</svg>
													<span class="text-[10px] truncate w-full">{file.name}</span>
												</div>
											{/if}

											<div class="absolute top-2 right-2 flex flex-col gap-2 z-10">
												<button
													class="bg-white/95 text-slate-700 p-2 rounded-full hover:bg-white hover:text-blue-600 shadow-sm transition-colors"
													on:click|stopPropagation={() => openPreview(file)}
													title="Lihat"
												>
													<svg
														xmlns="http://www.w3.org/2000/svg"
														class="h-4 w-4"
														fill="none"
														viewBox="0 0 24 24"
														stroke="currentColor"
													>
														<path
															stroke-linecap="round"
															stroke-linejoin="round"
															stroke-width="2"
															d="M15 12a3 3 0 11-6 0 3 3 0 016 0z"
														/>
														<path
															stroke-linecap="round"
															stroke-linejoin="round"
															stroke-width="2"
															d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z"
														/>
													</svg>
												</button>

												{#if canEditLaporan}
													<button
														class="bg-white/95 text-slate-700 p-2 rounded-full hover:bg-red-500 hover:text-white shadow-sm transition-colors"
														on:click|stopPropagation={() => removeFile(i)}
														title="Hapus berkas"
													>
														<svg
															xmlns="http://www.w3.org/2000/svg"
															class="h-4 w-4"
															fill="none"
															viewBox="0 0 24 24"
															stroke="currentColor"
														>
															<path
																stroke-linecap="round"
																stroke-linejoin="round"
																stroke-width="2"
																d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16"
															/>
														</svg>
													</button>
												{/if}
											</div>

											<div
												class="absolute bottom-2 right-2 bg-black/75 text-white text-[9px] px-1.5 py-0.5 rounded pointer-events-none z-0"
											>
												{new Date(file.timestamp).toLocaleDateString()}
											</div>
										</div>
									{/each}
								</div>
							{/if}
						</div>
					</div>

					{#if canEditLaporan}
						<div
							class="bg-slate-50 border-t border-slate-100 p-4 sm:p-6 -mx-4 sm:-mx-6 md:-mx-8 -mb-4 sm:-mb-6 md:-mb-8 flex flex-col sm:flex-row justify-end gap-3 rounded-b-xl mt-8"
						>
							<Button
								variant="outline"
								size="lg"
								disabled={$loadingStore}
								class="border-blue-200 text-blue-700 hover:bg-blue-50 px-6 w-full sm:w-auto"
								on:click={saveDraftLaporan}
							>
								Simpan Draf
							</Button>
							<Button
								size="lg"
								disabled={$loadingStore}
								class="bg-[#1B2856] hover:bg-[#131D42] text-white px-7 w-full sm:w-auto"
								on:click={submitLaporan}
							>
								Kirim {hasSeparatePimpinan
									? activeReportScope === 'pimpinan'
										? 'Laporan Pimpinan'
										: 'Laporan Staf / Pendamping'
									: 'Laporan Kegiatan'}
							</Button>
						</div>
					{/if}
				</div>
			</div>
		{/if}

		{#if currentTab === 'rincian'}
			<!-- Form Input Rincian Biaya (Integrated from CostModal) -->
			<div class="bg-white rounded-xl shadow-sm border border-slate-200 overflow-hidden mt-8">
				<div class="p-4 sm:p-6 md:p-8 space-y-4">
					{#if hasStakeholderWithoutPimpinanRecord && canEditLaporan}
						<div class="rounded-xl border border-blue-200 bg-blue-50/70 p-4 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
							<div class="text-xs text-slate-700 space-y-0.5">
								<p class="font-bold text-[#1B2856]">
									Perjalanan ini mendampingi {stakeholderPimpinanName}
								</p>
								<p>
									Belum ada form terpisah untuk Rincian Biaya &amp; Uang Representasi Pimpinan pada SPD ini.
								</p>
							</div>
							<Button
								type="button"
								disabled={addingPimpinanRecord}
								on:click={attachPimpinanRecordToSpd}
								class="bg-[#1B2856] hover:bg-[#131D42] text-white text-xs px-4 py-2 shrink-0"
							>
								{addingPimpinanRecord ? 'Menambahkan...' : '+ Tambahkan Rincian Biaya Pimpinan'}
							</Button>
						</div>
					{/if}
					{#each orderedRincianRecords as empRecord, index}
						{@const empId = empRecord.id}
						{@const isEmpPimpinan = isPimpinanRecord(empRecord)}
						{@const isEmpReadOnly = !canEditEmployeeRincian(empRecord)}
						{@const isEmpSelf = isEmployeeSelf(empRecord)}
						{@const showPimpinanSectionHeader = hasSeparatePimpinan && index === 0 && isEmpPimpinan}
						{@const showStaffSectionHeader = hasSeparatePimpinan && !isEmpPimpinan && index === pimpinanRecords.length}

						{#if showPimpinanSectionHeader}
							<div class="flex flex-wrap items-center justify-between gap-2 pb-1">
								<div class="flex items-center gap-2">
									<span class="h-5 w-1 rounded-full bg-[#1B2856]"></span>
									<h3 class="text-sm font-bold text-slate-900 ">
										Rincian Biaya Pimpinan ({pimpinanRecords.length})
									</h3>
								</div>
								<div class="flex flex-wrap items-center gap-2">
									<span class="text-[11px] font-semibold text-[#1B2856] bg-blue-50 border border-blue-200 px-2.5 py-0.5 rounded-full">
										Terpisah dari Staf + Uang Representasi
									</span>
									{#if canEditEmployeeRincian(empRecord)}
										<button
											type="button"
											disabled={deletingPimpinan}
											on:click={() => requestDeletePimpinan(empRecord)}
											class="inline-flex items-center gap-1 rounded-lg border border-red-200 bg-red-50 px-2.5 py-1 text-[11px] font-semibold text-red-700 hover:bg-red-100 transition-colors cursor-pointer disabled:opacity-50"
										>
											Hapus Biaya Pimpinan
										</button>
									{/if}
								</div>
							</div>
						{/if}

						{#if showStaffSectionHeader}
							<div class="flex flex-wrap items-center justify-between gap-2 pt-4 mt-2 border-t border-slate-200 pb-1">
								<div class="flex items-center gap-2">
									<span class="h-5 w-1 rounded-full bg-slate-500"></span>
									<h3 class="text-sm font-bold text-slate-800 ">
										Rincian Biaya Staf / Pendamping ({staffRecords.length})
									</h3>
								</div>
							</div>
						{/if}

						{#if localCosts[empId]}
							<div
								id="form-rincian-{empId}"
								class="bg-white rounded-xl shadow-xs overflow-hidden scroll-mt-24 border {isEmpReadOnly
									? 'border-slate-200'
									: isEmpPimpinan
										? 'border-blue-300'
										: 'border-indigo-200'}"
							>
								<button
									type="button"
									class="w-full flex items-center justify-between p-4 transition-colors font-semibold text-left rounded-t-xl {localCosts[
										empId
									]._expanded
										? 'rounded-b-none'
										: 'rounded-b-xl'} {isEmpReadOnly
										? 'bg-slate-100 hover:bg-slate-200/80 text-slate-700'
										: isEmpPimpinan
											? 'bg-[#1B2856] hover:bg-[#131D42] text-white'
											: 'bg-[#1B2856] hover:bg-[#131D42] text-white'}"
									on:click={() => {
										localCosts[empId]._expanded = !localCosts[empId]._expanded;
										localCosts = { ...localCosts };
									}}
								>
									<div class="flex items-center gap-2.5 min-w-0">
										<span class="text-sm truncate">{empRecord.employee?.name || 'Petugas'}</span>
										{#if isEmpPimpinan}
											<span
												class="inline-flex items-center rounded-md bg-white/20 px-2 py-0.5 text-[10px] font-bold  text-white shrink-0"
											>
												Pimpinan
											</span>
										{/if}
										{#if isEmpSelf && !isEmpReadOnly}
											<span
												class="inline-flex items-center rounded-md bg-white/20 px-2 py-0.5 text-[10px] font-bold  text-white"
											>
												Anda
											</span>
										{:else if isEmpReadOnly}
											<span
												class="inline-flex items-center gap-1 rounded-md bg-white border border-slate-200 px-2 py-0.5 text-[10px] font-semibold text-slate-500"
											>
												<svg
													xmlns="http://www.w3.org/2000/svg"
													class="h-3 w-3"
													fill="none"
													viewBox="0 0 24 24"
													stroke="currentColor"
													stroke-width="2"
												>
													<path
														stroke-linecap="round"
														stroke-linejoin="round"
														d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z"
													/>
												</svg>
												Hanya Lihat
											</span>
										{/if}
									</div>
									<svg
										xmlns="http://www.w3.org/2000/svg"
										class="h-5 w-5 shrink-0 transform transition-transform duration-200 {localCosts[
											empId
										]._expanded
											? 'rotate-180'
											: ''}"
										viewBox="0 0 20 20"
										fill="currentColor"
									>
										<path
											fill-rule="evenodd"
											d="M5.293 7.293a1 1 0 011.414 0L10 10.586l3.293-3.293a1 1 0 111.414 1.414l-4 4a1 1 0 01-1.414 0l-4-4a1 1 0 010-1.414z"
											clip-rule="evenodd"
										/>
									</svg>
								</button>

								{#if localCosts[empId]._expanded}
									<div
										class="p-4 md:p-6 bg-slate-50/30 grid gap-4 md:gap-6 border-t border-slate-200"
									>
										{#if isEmpReadOnly && $userStore.role !== 'kasubag'}
											<div
												class="col-span-1 md:col-span-2 flex items-center gap-2 rounded-lg border border-slate-200 bg-slate-100/80 px-3.5 py-2.5 text-xs text-slate-600"
											>
												<svg
													xmlns="http://www.w3.org/2000/svg"
													class="h-4 w-4 text-slate-400 shrink-0"
													fill="none"
													viewBox="0 0 24 24"
													stroke="currentColor"
													stroke-width="2"
												>
													<path
														stroke-linecap="round"
														stroke-linejoin="round"
														d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z"
													/>
												</svg>
												<span>
													Mode hanya lihat. Anda hanya dapat mengedit rincian biaya atas nama akun
													Anda sendiri.
												</span>
											</div>
										{/if}

										<!-- Location Tabs -->
										<div class="col-span-1 md:col-span-2 -mb-2">
											<Label
												class="text-[10px] md:text-xs font-semibold uppercase text-slate-500 tracking-wider mb-2 block"
											>
												Pilih Lokasi
											</Label>
											<div class="flex gap-2 overflow-x-auto pb-2">
												{#each getLocations(empRecord) as loc, idx}
													<button
														class={cn(
															'px-4 py-2 rounded-lg text-sm font-semibold whitespace-nowrap transition-colors border',
															localCosts[empId].selectedLocationIndex === idx
																? 'bg-[#1B2856] text-white border-[#1B2856] shadow-sm'
																: 'bg-white text-slate-600 border-slate-200 hover:bg-slate-50 hover:border-slate-300'
														)}
														on:click={() => {
															localCosts[empId].selectedLocationIndex = idx;
															localCosts = { ...localCosts };
														}}
													>
														{loc.province
															? toTitleCase(loc.province)
															: toTitleCase(empRecord.province)}{loc.location
															? ` · ${toTitleCase(loc.location)}`
															: ''}
													</button>
												{/each}
											</div>
										</div>

										{#each getLocations(empRecord) as loc, idx}
											{#if localCosts[empId].selectedLocationIndex === idx && localCosts[empId].costs.details && localCosts[empId].costs.details[idx]}
												{@const detail = localCosts[empId].costs.details[idx]}
												{@const sbmDays = getDaysForLocation(loc, empRecord, idx)}
												{@const sbmRate = getRateForLocation(loc, empRecord)}
												{@const sbmTotal = sbmDays * sbmRate}

												<!-- Mode Transportasi -->
												<div
													class="p-3 md:p-4 bg-white rounded-xl border border-slate-200 shadow-sm w-full space-y-1.5"
												>
													<Label
														class="text-[10px] md:text-xs font-semibold uppercase text-slate-500 tracking-wider"
													>
														Mode Transportasi
													</Label>
													<Select
														disabled={isEmpReadOnly}
														bind:value={detail.transportMode}
														on:change={() => {
															recalculateTotal(empId);
															localCosts = { ...localCosts };
														}}
														class="bg-slate-50 border-slate-200 h-9 md:h-10 text-sm"
													>
														<option value="Pesawat/Kendaraan Umum">Pesawat/Kendaraan Umum</option>
														<option value="Mobil">Mobil</option>
													</Select>
												</div>

												<!-- Uang Harian SBM (Specific to Location) -->
												<div
													class="p-3 md:p-4 bg-blue-50/50 rounded-xl border border-blue-100 space-y-2.5 md:space-y-3 w-full"
												>
													<div
														class="flex flex-wrap justify-between items-center gap-2 border-b border-blue-200 pb-2 mb-2"
													>
														<h4
															class="text-xs md:text-sm font-semibold text-blue-800 flex items-center gap-1.5"
														>
															<svg
																xmlns="http://www.w3.org/2000/svg"
																class="h-3.5 w-3.5 md:h-4 md:w-4 text-blue-500"
																fill="none"
																viewBox="0 0 24 24"
																stroke="currentColor"
															>
																<path
																	stroke-linecap="round"
																	stroke-linejoin="round"
																	stroke-width="2"
																	d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z"
																/>
															</svg>
															Uang Harian (SBM)
														</h4>
														<span class="text-base md:text-lg font-bold text-blue-700">
															{formatCurrency(sbmTotal)}
														</span>
													</div>

													<div
														class="bg-white p-3 rounded-lg border border-blue-100 shadow-sm space-y-2"
													>
														<div
															class="flex flex-wrap md:flex-nowrap items-center gap-2 md:gap-3 text-xs text-slate-600"
														>
															<div class="flex-none pr-2 border-r border-slate-100">
																<span
																	class="block text-[9px]  text-slate-400 font-semibold mb-0.5"
																>
																	Durasi
																</span>
																<span class="font-medium whitespace-nowrap">{sbmDays} Hari</span>
															</div>
															<div class="flex-1 min-w-0 overflow-hidden">
																<span
																	class="block text-[9px]  text-slate-400 font-semibold mb-0.5"
																>
																	Rate Estimasi
																</span>
																<span class="font-medium truncate block w-full">
																	{formatCurrency(sbmRate)}
																	<span class="text-[9px] text-slate-400 font-normal">/ hari</span>
																</span>
															</div>
														</div>
													</div>
												</div>

												<!-- Tiket & Boarding Pass / Biaya Operasional Mobil -->
												{#if detail.transportMode === 'Mobil'}
													<div
														class="p-3 md:p-4 bg-white rounded-xl border border-slate-200 shadow-sm space-y-4 w-full"
													>
														<div
															class="flex flex-col sm:flex-row sm:items-center justify-between gap-2 border-b border-slate-100 pb-3"
														>
															<div>
																<h4
																	class="text-xs md:text-sm font-semibold text-slate-800 flex items-center gap-1.5"
																>
																	<svg
																		xmlns="http://www.w3.org/2000/svg"
																		class="h-4 w-4 text-[#1B2856]"
																		fill="none"
																		viewBox="0 0 24 24"
																		stroke="currentColor"
																	>
																		<path
																			stroke-linecap="round"
																			stroke-linejoin="round"
																			stroke-width="2"
																			d="M8 7h12m0 0l-4-4m4 4l-4 4m0 6H4m0 0l4 4m-4-4l4-4"
																		/>
																	</svg>
																	Bukti Pembayaran Operasional Mobil
																</h4>
																<p class="text-[11px] text-slate-500 mt-0.5">
																	Unggah struk/bukti pembayaran bensin (BBM), tol, parkir, atau
																	biaya operasional mobil lainnya.
																</p>
															</div>
															<span class="text-xs font-mono font-semibold text-slate-700 shrink-0">
																Subtotal: {formatCurrency(sumCarCosts(detail))}
															</span>
														</div>

														{#if !isEmpReadOnly}
															<div class="flex flex-wrap items-center gap-2">
																<button
																	type="button"
																	class="inline-flex items-center gap-1 rounded-lg border border-blue-200 bg-blue-50 px-3 py-1.5 text-xs font-medium text-blue-700 hover:bg-blue-100 transition-colors cursor-pointer"
																	on:click={() => addCarExpense(empId, idx, 'Bensin / BBM')}
																>
																	+ Bensin / BBM
																</button>
																<button
																	type="button"
																	class="inline-flex items-center gap-1 rounded-lg border border-blue-200 bg-blue-50 px-3 py-1.5 text-xs font-medium text-blue-700 hover:bg-blue-100 transition-colors cursor-pointer"
																	on:click={() => addCarExpense(empId, idx, 'Tol')}
																>
																	+ Tol
																</button>
																<button
																	type="button"
																	class="inline-flex items-center gap-1 rounded-lg border border-blue-200 bg-blue-50 px-3 py-1.5 text-xs font-medium text-blue-700 hover:bg-blue-100 transition-colors cursor-pointer"
																	on:click={() => addCarExpense(empId, idx, 'Parkir')}
																>
																	+ Parkir
																</button>
																<button
																	type="button"
																	class="inline-flex items-center gap-1 rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50 transition-colors cursor-pointer"
																	on:click={() => addCarExpense(empId, idx, '')}
																>
																	+ Lainnya
																</button>
															</div>
														{/if}

														<div class="space-y-3">
															{#if detail.additionalCosts && detail.additionalCosts.filter((c) => c.category === 'mobil').length > 0}
																{#each detail.additionalCosts as cost, costIdx}
																	{#if cost.category === 'mobil'}
																		<div
																			class="bg-slate-50 p-3 border border-slate-200 rounded-lg relative"
																		>
																			{#if !isEmpReadOnly}
																				<button
																					type="button"
																					aria-label="Hapus biaya mobil"
																					class="absolute -top-2 -right-2 bg-red-100 text-red-600 rounded-full p-1 border border-red-200 hover:bg-red-200 transition-colors shadow-sm"
																					on:click={() => removeAdditionalCost(empId, costIdx, idx)}
																				>
																					<svg
																						xmlns="http://www.w3.org/2000/svg"
																						class="h-3 w-3"
																						viewBox="0 0 20 20"
																						fill="currentColor"
																					>
																						<path
																							fill-rule="evenodd"
																							d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z"
																							clip-rule="evenodd"
																						/>
																					</svg>
																				</button>
																			{/if}
																			<div class="grid grid-cols-1 md:grid-cols-2 gap-3">
																				<div class="space-y-1.5">
																					<Label
																						class="text-[10px] font-semibold uppercase text-slate-500 tracking-wider"
																					>
																						Jenis Pengeluaran
																					</Label>
																					<Input
																						type="text"
																						disabled={isEmpReadOnly}
																						placeholder="Cth: Bensin, Tol, Parkir, Cuci Mobil"
																						bind:value={detail.additionalCosts[costIdx].name}
																						class="h-9 text-xs bg-white border-slate-200"
																					/>
																				</div>
																				<div class="space-y-1.5">
																					<Label
																						class="text-[10px] font-semibold uppercase text-slate-500 tracking-wider"
																					>
																						Nominal
																					</Label>
																					<div class="relative">
																						<span
																							class="absolute left-2.5 top-2 text-slate-400 text-xs"
																						>
																							Rp
																						</span>
																						<Input
																							type="text"
																							disabled={isEmpReadOnly}
																							value={formatInputNumber(cost.amount)}
																							on:input={(e) =>
																								updateAdditionalCostAmount(empId, costIdx, e, idx)}
																							class="pl-8 h-9 text-xs bg-white border-slate-200"
																						/>
																					</div>
																				</div>
																				<div
																					class="md:col-span-2 pt-2 border-t border-slate-200/70"
																				>
																					<span
																						class="block text-[10px] font-semibold uppercase text-slate-500 tracking-wider mb-2"
																					>
																						Bukti Pembayaran / Struk (PDF/Gambar)
																					</span>
																					{#if !cost.file}
																						{#if !isEmpReadOnly}
																							<label
																								class="flex flex-col items-center justify-center w-full h-14 border border-dashed border-slate-300 rounded-lg cursor-pointer bg-white hover:bg-slate-50 hover:border-blue-400 transition-colors group"
																							>
																								<div
																									class="flex flex-col items-center justify-center py-1 pointer-events-none"
																								>
																									<svg
																										xmlns="http://www.w3.org/2000/svg"
																										class="w-3.5 h-3.5 mb-1 text-slate-400 group-hover:text-blue-500 transition-colors"
																										fill="none"
																										viewBox="0 0 24 24"
																										stroke="currentColor"
																									>
																										<path
																											stroke-linecap="round"
																											stroke-linejoin="round"
																											stroke-width="2"
																											d="M7 16a4 4 0 01-.88-7.903A5 5 0 1115.9 6L16 6a5 5 0 011 9.9M15 13l-3-3m0 0l-3 3m3-3v12"
																										/>
																									</svg>
																									<p
																										class="text-[10px] text-slate-500 text-center px-2"
																									>
																										<span class="font-semibold text-blue-600">
																											Klik unggah bukti
																										</span> atau seret berkas
																									</p>
																								</div>
																								<input
																									type="file"
																									class="hidden"
																									on:change={(e) =>
																										handleAdditionalFileSelect(
																											empId,
																											e,
																											costIdx,
																											idx
																										)}
																								/>
																							</label>
																						{/if}
																					{:else}
																						<div
																							class="flex items-center justify-between gap-2 bg-white p-2 rounded-md border border-slate-200 w-full"
																						>
																							<span class="text-xs text-slate-700 truncate flex-1">
																								{cost.file.name}
																							</span>
																							<div class="flex gap-2 shrink-0 text-[10px]">
																								<button
																									type="button"
																									class="inline-flex items-center justify-center px-2.5 py-1 bg-blue-50 hover:bg-blue-100 text-blue-700 font-medium rounded-md border border-blue-200 transition-colors"
																									on:click={() => openPreview(cost.file)}
																								>
																									Lihat
																								</button>
																								{#if !isEmpReadOnly}
																									<button
																										type="button"
																										class="inline-flex items-center justify-center px-2.5 py-1 bg-red-50 hover:bg-red-100 text-red-600 font-medium rounded-md border border-red-200 transition-colors"
																										on:click={() =>
																											removeAdditionalFile(empId, costIdx, idx)}
																									>
																										Hapus
																									</button>
																								{/if}
																							</div>
																						</div>
																					{/if}
																				</div>
																			</div>
																		</div>
																	{/if}
																{/each}
															{:else}
																<div
																	class="text-center p-5 border border-dashed border-slate-300 rounded-lg text-xs text-slate-500 bg-slate-50/50"
																>
																	Belum ada bukti pembayaran mobil (bensin, tol, parkir, dll.). Klik
																	tombol di atas untuk menambahkan.
																</div>
															{/if}
														</div>
													</div>
												{:else}
													<!-- Tiket & Boarding Pass -->
													<div
														class="p-3 md:p-4 bg-white rounded-xl border border-slate-200 shadow-sm space-y-4 w-full"
													>
														<div class="flex justify-between items-center">
															<h4
																class="text-xs md:text-sm font-semibold text-slate-700 flex items-center gap-1.5"
															>
																<svg
																	xmlns="http://www.w3.org/2000/svg"
																	class="h-3.5 w-3.5 md:h-4 md:w-4 text-blue-500"
																	fill="none"
																	viewBox="0 0 24 24"
																	stroke="currentColor"
																>
																	<path
																		stroke-linecap="round"
																		stroke-linejoin="round"
																		stroke-width="2"
																		d="M3.055 11H5a2 2 0 012 2v1a2 2 0 002 2 2 2 0 012 2v2.945M8 3.935V5.5A2.5 2.5 0 0010.5 8h.5a2 2 0 012 2 2 2 0 104 0 2 2 0 012-2h1.064M15 20.488V18a2 2 0 012-2h3.064M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
																	/>
																</svg>
																Tiket & Boarding Pass
															</h4>
														</div>

														<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
															<!-- Tiket Berangkat -->
															<div
																class="space-y-2 p-3 border border-slate-100 bg-slate-50 rounded-lg"
															>
																<Label
																	class="text-[10px] md:text-xs font-semibold uppercase text-slate-500 tracking-wider block"
																>
																	Tiket Berangkat
																</Label>
																<div class="relative">
																	<span
																		class="absolute left-2.5 top-2 md:top-2.5 text-slate-400 text-xs md:text-sm"
																	>
																		Rp
																	</span>
																	<Input
																		type="text"
																		disabled={isEmpReadOnly}
																		value={formatInputNumber(detail.ticketGo)}
																		on:input={(e) => updateCost(empId, 'ticketGo', e, idx)}
																		class="pl-8 md:pl-9 h-9 md:h-10 text-sm bg-white border-slate-200 focus:bg-white"
																	/>
																</div>
																{#if !detail.ticketGoFile && !isEmpReadOnly}
																	<label
																		class="flex flex-col items-center justify-center w-full h-16 border border-dashed border-slate-300 rounded-lg cursor-pointer bg-white hover:bg-slate-50 hover:border-blue-400 transition-colors group mt-1"
																	>
																		<div
																			class="flex flex-col items-center justify-center pt-2 pb-2 pointer-events-none"
																		>
																			<svg
																				xmlns="http://www.w3.org/2000/svg"
																				class="w-4 h-4 mb-1 text-slate-400 group-hover:text-blue-500 transition-colors"
																				fill="none"
																				viewBox="0 0 24 24"
																				stroke="currentColor"
																			>
																				<path
																					stroke-linecap="round"
																					stroke-linejoin="round"
																					stroke-width="2"
																					d="M7 16a4 4 0 01-.88-7.903A5 5 0 1115.9 6L16 6a5 5 0 011 9.9M15 13l-3-3m0 0l-3 3m3-3v12"
																				/>
																			</svg>
																			<p class="text-[9px] text-slate-500 text-center px-2">
																				<span class="font-semibold text-blue-600">
																					Klik untuk unggah
																				</span> atau seret file
																			</p>
																		</div>
																		<input
																			type="file"
																			class="hidden"
																			on:change={(e) =>
																				handleSpecificFileSelect(empId, e, 'ticketGoFile', idx)}
																		/>
																	</label>
																{/if}
																{#if detail.ticketGoFile}
																	<div
																		class="flex items-center justify-between p-2 mt-2 bg-white border border-slate-200 rounded-md"
																	>
																		<span
																			class="text-[10px] md:text-xs text-slate-700 truncate mr-2 flex-1"
																		>
																			{detail.ticketGoFile.name}
																		</span>
																		<div class="flex gap-2 shrink-0 text-[10px]">
																			<button
																				type="button"
																				class="inline-flex items-center justify-center px-2 py-1 md:px-2.5 md:py-1 bg-blue-50 hover:bg-blue-100 text-blue-700 font-medium rounded-md border border-blue-200 transition-colors"
																				on:click={() => openPreview(detail.ticketGoFile)}
																			>
																				Lihat
																			</button>
																			{#if !isEmpReadOnly}
																				<button
																					type="button"
																					class="inline-flex items-center justify-center px-2 py-1 md:px-2.5 md:py-1 bg-red-50 hover:bg-red-100 text-red-600 font-medium rounded-md border border-red-200 transition-colors"
																					on:click={() =>
																						removeSpecificFile(empId, 'ticketGoFile', idx)}
																				>
																					Hapus
																				</button>
																			{/if}
																		</div>
																	</div>
																{/if}
															</div>

															<!-- Tiket Pulang -->
															<div
																class="space-y-2 p-3 border border-slate-100 bg-slate-50 rounded-lg"
															>
																<Label
																	class="text-[10px] md:text-xs font-semibold uppercase text-slate-500 tracking-wider block"
																>
																	Tiket Pulang
																</Label>
																<div class="relative">
																	<span
																		class="absolute left-2.5 top-2 md:top-2.5 text-slate-400 text-xs md:text-sm"
																	>
																		Rp
																	</span>
																	<Input
																		type="text"
																		disabled={isEmpReadOnly}
																		value={formatInputNumber(detail.ticketBack)}
																		on:input={(e) => updateCost(empId, 'ticketBack', e, idx)}
																		class="pl-8 md:pl-9 h-9 md:h-10 text-sm bg-white border-slate-200 focus:bg-white"
																	/>
																</div>
																{#if !detail.ticketBackFile && !isEmpReadOnly}
																	<label
																		class="flex flex-col items-center justify-center w-full h-16 border border-dashed border-slate-300 rounded-lg cursor-pointer bg-white hover:bg-slate-50 hover:border-blue-400 transition-colors group mt-1"
																	>
																		<div
																			class="flex flex-col items-center justify-center pt-2 pb-2 pointer-events-none"
																		>
																			<svg
																				xmlns="http://www.w3.org/2000/svg"
																				class="w-4 h-4 mb-1 text-slate-400 group-hover:text-blue-500 transition-colors"
																				fill="none"
																				viewBox="0 0 24 24"
																				stroke="currentColor"
																			>
																				<path
																					stroke-linecap="round"
																					stroke-linejoin="round"
																					stroke-width="2"
																					d="M7 16a4 4 0 01-.88-7.903A5 5 0 1115.9 6L16 6a5 5 0 011 9.9M15 13l-3-3m0 0l-3 3m3-3v12"
																				/>
																			</svg>
																			<p class="text-[9px] text-slate-500 text-center px-2">
																				<span class="font-semibold text-blue-600">
																					Klik untuk unggah
																				</span> atau seret file
																			</p>
																		</div>
																		<input
																			type="file"
																			class="hidden"
																			on:change={(e) =>
																				handleSpecificFileSelect(empId, e, 'ticketBackFile', idx)}
																		/>
																	</label>
																{/if}
																{#if detail.ticketBackFile}
																	<div
																		class="flex items-center justify-between p-2 mt-2 bg-white border border-slate-200 rounded-md"
																	>
																		<span
																			class="text-[10px] md:text-xs text-slate-700 truncate mr-2 flex-1"
																		>
																			{detail.ticketBackFile.name}
																		</span>
																		<div class="flex gap-2 shrink-0 text-[10px]">
																			<button
																				type="button"
																				class="inline-flex items-center justify-center px-2 py-1 md:px-2.5 md:py-1 bg-blue-50 hover:bg-blue-100 text-blue-700 font-medium rounded-md border border-blue-200 transition-colors"
																				on:click={() => openPreview(detail.ticketBackFile)}
																			>
																				Lihat
																			</button>
																			{#if !isEmpReadOnly}
																				<button
																					type="button"
																					class="inline-flex items-center justify-center px-2 py-1 md:px-2.5 md:py-1 bg-red-50 hover:bg-red-100 text-red-600 font-medium rounded-md border border-red-200 transition-colors"
																					on:click={() =>
																						removeSpecificFile(empId, 'ticketBackFile', idx)}
																				>
																					Hapus
																				</button>
																			{/if}
																		</div>
																	</div>
																{/if}
															</div>

															<!-- Boarding Pass -->
															<div
																class="space-y-2 p-3 border border-slate-100 bg-slate-50 rounded-lg md:col-span-2 flex flex-col justify-center"
															>
																<Label
																	class="text-[10px] md:text-xs font-semibold uppercase text-slate-500 tracking-wider block"
																>
																	Boarding Pass
																</Label>

																{#if detail.boardingPassFiles && detail.boardingPassFiles.length > 0}
																	<div class="grid grid-cols-1 md:grid-cols-2 gap-2 mt-2">
																		{#each detail.boardingPassFiles as bpFile, bpIdx}
																			<div
																				class="flex items-center justify-between p-2 bg-white border border-slate-200 rounded-md w-full"
																			>
																				<span
																					class="text-[10px] md:text-xs text-slate-700 truncate mr-2 flex-1"
																				>
																					{bpFile.name}
																				</span>
																				<div class="flex gap-2 shrink-0 text-[10px]">
																					<button
																						type="button"
																						class="inline-flex items-center justify-center px-2 py-1 md:px-2.5 md:py-1 bg-blue-50 hover:bg-blue-100 text-blue-700 font-medium rounded-md border border-blue-200 transition-colors"
																						on:click={() => openPreview(bpFile)}
																					>
																						Lihat
																					</button>
																					{#if !isEmpReadOnly}
																						<button
																							type="button"
																							class="inline-flex items-center justify-center px-2 py-1 md:px-2.5 md:py-1 bg-red-50 hover:bg-red-100 text-red-600 font-medium rounded-md border border-red-200 transition-colors"
																							on:click={() =>
																								removeBoardingPassFile(empId, bpIdx, idx)}
																						>
																							Hapus
																						</button>
																					{/if}
																				</div>
																			</div>
																		{/each}
																	</div>
																{/if}

																{#if !isEmpReadOnly}
																	<label
																		class="flex flex-col items-center justify-center w-full h-12 border border-dashed border-slate-300 rounded-lg cursor-pointer bg-white hover:bg-slate-50 hover:border-blue-400 transition-colors group mt-2"
																	>
																		<div
																			class="flex items-center justify-center pointer-events-none gap-2"
																		>
																			<svg
																				xmlns="http://www.w3.org/2000/svg"
																				class="w-4 h-4 text-slate-400 group-hover:text-blue-500 transition-colors"
																				fill="none"
																				viewBox="0 0 24 24"
																				stroke="currentColor"
																			>
																				<path
																					stroke-linecap="round"
																					stroke-linejoin="round"
																					stroke-width="2"
																					d="M12 4v16m8-8H4"
																				/>
																			</svg>
																			<p class="text-[10px] md:text-xs font-semibold text-blue-600">
																				Tambah Boarding Pass
																			</p>
																		</div>
																		<input
																			type="file"
																			class="hidden"
																			on:change={(e) => handleBoardingPassFileSelect(empId, e, idx)}
																		/>
																	</label>
																{/if}

																<!-- Extend Tiket Items -->
																{#if detail.additionalCosts && detail.additionalCosts.length > 0}
																	{#each detail.additionalCosts as cost, costIdx}
																		{#if cost.name === 'Extend Tiket'}
																			<div
																				class="col-span-1 md:col-span-2 mt-4 relative pt-4 border-t border-slate-200"
																			>
																				{#if !isEmpReadOnly}
																					<button
																						type="button"
																						class="absolute top-2 right-0 bg-red-100 text-red-600 rounded-full p-1 border border-red-200 hover:bg-red-200 transition-colors shadow-sm z-10"
																						on:click={() =>
																							removeAdditionalCost(empId, costIdx, idx)}
																					>
																						<svg
																							xmlns="http://www.w3.org/2000/svg"
																							class="h-3 w-3"
																							viewBox="0 0 20 20"
																							fill="currentColor"
																						>
																							<path
																								fill-rule="evenodd"
																								d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z"
																								clip-rule="evenodd"
																							/>
																						</svg>
																					</button>
																				{/if}
																				<Label
																					class="text-[10px] md:text-xs font-bold uppercase text-blue-600 tracking-wider mb-3 block"
																				>
																					Extend Tiket {costIdx + 1}
																				</Label>
																				<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
																					<!-- Extend Tiket Berangkat -->
																					<div
																						class="space-y-2 p-3 border border-slate-100 bg-slate-50 rounded-lg"
																					>
																						<Label
																							class="text-[10px] md:text-xs font-semibold uppercase text-slate-500 tracking-wider block"
																						>
																							Tiket Berangkat
																						</Label>
																						<div class="relative">
																							<span
																								class="absolute left-2.5 top-2 md:top-2.5 text-slate-400 text-xs md:text-sm"
																							>
																								Rp
																							</span>
																							<Input
																								type="text"
																								disabled={isEmpReadOnly}
																								value={formatInputNumber(cost.ticketGo)}
																								on:input={(e) =>
																									updateAdditionalExtendCost(
																										empId,
																										costIdx,
																										'ticketGo',
																										e,
																										idx
																									)}
																								class="pl-8 md:pl-9 h-9 md:h-10 text-sm bg-white border-slate-200 focus:bg-white"
																							/>
																						</div>
																						{#if !cost.ticketGoFile && !isEmpReadOnly}
																							<label
																								class="flex flex-col items-center justify-center w-full h-16 border border-dashed border-slate-300 rounded-lg cursor-pointer bg-white hover:bg-slate-50 hover:border-blue-400 transition-colors group mt-1"
																							>
																								<div
																									class="flex flex-col items-center justify-center pt-2 pb-2 pointer-events-none"
																								>
																									<svg
																										xmlns="http://www.w3.org/2000/svg"
																										class="w-4 h-4 mb-1 text-slate-400 group-hover:text-blue-500 transition-colors"
																										fill="none"
																										viewBox="0 0 24 24"
																										stroke="currentColor"
																									>
																										<path
																											stroke-linecap="round"
																											stroke-linejoin="round"
																											stroke-width="2"
																											d="M7 16a4 4 0 01-.88-7.903A5 5 0 1115.9 6L16 6a5 5 0 011 9.9M15 13l-3-3m0 0l-3 3m3-3v12"
																										/>
																									</svg>
																									<p
																										class="text-[9px] text-slate-500 text-center px-2"
																									>
																										<span class="font-semibold text-blue-600">
																											Klik untuk unggah
																										</span> atau seret file
																									</p>
																								</div>
																								<input
																									type="file"
																									class="hidden"
																									on:change={(e) =>
																										handleAdditionalExtendSpecificFileSelect(
																											empId,
																											e,
																											'ticketGoFile',
																											costIdx,
																											idx
																										)}
																								/>
																							</label>
																						{/if}
																						{#if cost.ticketGoFile}
																							<div
																								class="flex items-center justify-between p-2 mt-2 bg-white border border-slate-200 rounded-md"
																							>
																								<span
																									class="text-[10px] md:text-xs text-slate-700 truncate mr-2 flex-1"
																								>
																									{cost.ticketGoFile.name}
																								</span>
																								<div class="flex gap-2 shrink-0 text-[10px]">
																									<button
																										type="button"
																										class="inline-flex items-center justify-center px-2 py-1 md:px-2.5 md:py-1 bg-blue-50 hover:bg-blue-100 text-blue-700 font-medium rounded-md border border-blue-200 transition-colors"
																										on:click={() => openPreview(cost.ticketGoFile)}
																									>
																										Lihat
																									</button>
																									{#if !isEmpReadOnly}
																										<button
																											type="button"
																											class="inline-flex items-center justify-center px-2 py-1 md:px-2.5 md:py-1 bg-red-50 hover:bg-red-100 text-red-600 font-medium rounded-md border border-red-200 transition-colors"
																											on:click={() =>
																												removeAdditionalExtendSpecificFile(
																													empId,
																													'ticketGoFile',
																													costIdx,
																													idx
																												)}
																										>
																											Hapus
																										</button>
																									{/if}
																								</div>
																							</div>
																						{/if}
																					</div>

																					<!-- Extend Tiket Pulang -->
																					<div
																						class="space-y-2 p-3 border border-slate-100 bg-slate-50 rounded-lg"
																					>
																						<Label
																							class="text-[10px] md:text-xs font-semibold uppercase text-slate-500 tracking-wider block"
																						>
																							Tiket Pulang
																						</Label>
																						<div class="relative">
																							<span
																								class="absolute left-2.5 top-2 md:top-2.5 text-slate-400 text-xs md:text-sm"
																							>
																								Rp
																							</span>
																							<Input
																								type="text"
																								disabled={isEmpReadOnly}
																								value={formatInputNumber(cost.ticketBack)}
																								on:input={(e) =>
																									updateAdditionalExtendCost(
																										empId,
																										costIdx,
																										'ticketBack',
																										e,
																										idx
																									)}
																								class="pl-8 md:pl-9 h-9 md:h-10 text-sm bg-white border-slate-200 focus:bg-white"
																							/>
																						</div>
																						{#if !cost.ticketBackFile && !isEmpReadOnly}
																							<label
																								class="flex flex-col items-center justify-center w-full h-16 border border-dashed border-slate-300 rounded-lg cursor-pointer bg-white hover:bg-slate-50 hover:border-blue-400 transition-colors group mt-1"
																							>
																								<div
																									class="flex flex-col items-center justify-center pt-2 pb-2 pointer-events-none"
																								>
																									<svg
																										xmlns="http://www.w3.org/2000/svg"
																										class="w-4 h-4 mb-1 text-slate-400 group-hover:text-blue-500 transition-colors"
																										fill="none"
																										viewBox="0 0 24 24"
																										stroke="currentColor"
																									>
																										<path
																											stroke-linecap="round"
																											stroke-linejoin="round"
																											stroke-width="2"
																											d="M7 16a4 4 0 01-.88-7.903A5 5 0 1115.9 6L16 6a5 5 0 011 9.9M15 13l-3-3m0 0l-3 3m3-3v12"
																										/>
																									</svg>
																									<p
																										class="text-[9px] text-slate-500 text-center px-2"
																									>
																										<span class="font-semibold text-blue-600">
																											Klik untuk unggah
																										</span> atau seret file
																									</p>
																								</div>
																								<input
																									type="file"
																									class="hidden"
																									on:change={(e) =>
																										handleAdditionalExtendSpecificFileSelect(
																											empId,
																											e,
																											'ticketBackFile',
																											costIdx,
																											idx
																										)}
																								/>
																							</label>
																						{/if}
																						{#if cost.ticketBackFile}
																							<div
																								class="flex items-center justify-between p-2 mt-2 bg-white border border-slate-200 rounded-md"
																							>
																								<span
																									class="text-[10px] md:text-xs text-slate-700 truncate mr-2 flex-1"
																								>
																									{cost.ticketBackFile.name}
																								</span>
																								<div class="flex gap-2 shrink-0 text-[10px]">
																									<button
																										type="button"
																										class="inline-flex items-center justify-center px-2 py-1 md:px-2.5 md:py-1 bg-blue-50 hover:bg-blue-100 text-blue-700 font-medium rounded-md border border-blue-200 transition-colors"
																										on:click={() =>
																											openPreview(cost.ticketBackFile)}
																									>
																										Lihat
																									</button>
																									{#if !isEmpReadOnly}
																										<button
																											type="button"
																											class="inline-flex items-center justify-center px-2 py-1 md:px-2.5 md:py-1 bg-red-50 hover:bg-red-100 text-red-600 font-medium rounded-md border border-red-200 transition-colors"
																											on:click={() =>
																												removeAdditionalExtendSpecificFile(
																													empId,
																													'ticketBackFile',
																													costIdx,
																													idx
																												)}
																										>
																											Hapus
																										</button>
																									{/if}
																								</div>
																							</div>
																						{/if}
																					</div>

																					<!-- Extend Boarding Pass -->
																					<div
																						class="space-y-2 p-3 border border-slate-100 bg-slate-50 rounded-lg md:col-span-2 flex flex-col justify-center"
																					>
																						<Label
																							class="text-[10px] md:text-xs font-semibold uppercase text-slate-500 tracking-wider block"
																						>
																							Boarding Pass
																						</Label>

																						{#if cost.boardingPassFiles && cost.boardingPassFiles.length > 0}
																							<div
																								class="grid grid-cols-1 md:grid-cols-2 gap-2 mt-2"
																							>
																								{#each cost.boardingPassFiles as bpFile, bpIdx}
																									<div
																										class="flex items-center justify-between p-2 bg-white border border-slate-200 rounded-md w-full"
																									>
																										<span
																											class="text-[10px] md:text-xs text-slate-700 truncate mr-2 flex-1"
																										>
																											{bpFile.name}
																										</span>
																										<div class="flex gap-2 shrink-0 text-[10px]">
																											<button
																												type="button"
																												class="inline-flex items-center justify-center px-2 py-1 md:px-2.5 md:py-1 bg-blue-50 hover:bg-blue-100 text-blue-700 font-medium rounded-md border border-blue-200 transition-colors"
																												on:click={() => openPreview(bpFile)}
																											>
																												Lihat
																											</button>
																											{#if !isEmpReadOnly}
																												<button
																													type="button"
																													class="inline-flex items-center justify-center px-2 py-1 md:px-2.5 md:py-1 bg-red-50 hover:bg-red-100 text-red-600 font-medium rounded-md border border-red-200 transition-colors"
																													on:click={() =>
																														removeAdditionalExtendBoardingPass(
																															empId,
																															bpIdx,
																															costIdx,
																															idx
																														)}
																												>
																													Hapus
																												</button>
																											{/if}
																										</div>
																									</div>
																								{/each}
																							</div>
																						{/if}

																						{#if !isEmpReadOnly}
																							<label
																								class="flex flex-col items-center justify-center w-full h-12 border border-dashed border-slate-300 rounded-lg cursor-pointer bg-white hover:bg-slate-50 hover:border-blue-400 transition-colors group mt-2"
																							>
																								<div
																									class="flex items-center justify-center pointer-events-none gap-2"
																								>
																									<svg
																										xmlns="http://www.w3.org/2000/svg"
																										class="w-4 h-4 text-slate-400 group-hover:text-blue-500 transition-colors"
																										fill="none"
																										viewBox="0 0 24 24"
																										stroke="currentColor"
																									>
																										<path
																											stroke-linecap="round"
																											stroke-linejoin="round"
																											stroke-width="2"
																											d="M12 4v16m8-8H4"
																										/>
																									</svg>
																									<p
																										class="text-[10px] md:text-xs font-semibold text-blue-600"
																									>
																										Tambah Boarding Pass
																									</p>
																								</div>
																								<input
																									type="file"
																									class="hidden"
																									on:change={(e) =>
																										handleAdditionalExtendBoardingPassSelect(
																											empId,
																											e,
																											costIdx,
																											idx
																										)}
																								/>
																							</label>
																						{/if}
																					</div>
																				</div>
																			</div>
																		{/if}
																	{/each}
																{/if}

																{#if !isEmpReadOnly}
																	<button
																		type="button"
																		class="mt-3 w-full flex items-center justify-center gap-1.5 px-3 py-2 rounded-md bg-blue-50 text-blue-700 border border-blue-200 text-xs font-bold  hover:bg-blue-100 transition-colors shadow-sm"
																		on:click={() => addExtendTicket(empId, idx)}
																	>
																		<svg
																			xmlns="http://www.w3.org/2000/svg"
																			class="h-4 w-4"
																			viewBox="0 0 20 20"
																			fill="currentColor"
																		>
																			<path
																				fill-rule="evenodd"
																				d="M10 3a1 1 0 011 1v5h5a1 1 0 110 2h-5v5a1 1 0 11-2 0v-5H4a1 1 0 110-2h5V4a1 1 0 011-1z"
																				clip-rule="evenodd"
																			/>
																		</svg>
																		Extend Tiket
																	</button>
																{/if}
															</div>
														</div>
													</div>
												{/if}

												<!-- Hotel -->
												<div
													class="p-3 md:p-4 bg-white rounded-xl border border-slate-200 shadow-sm space-y-3 w-full"
												>
													<div class="flex justify-between items-center mb-1">
														<h4
															class="text-xs md:text-sm font-semibold text-slate-700 flex items-center gap-1.5 md:gap-2"
														>
															<svg
																xmlns="http://www.w3.org/2000/svg"
																class="h-3.5 w-3.5 md:h-4 md:w-4 text-blue-500"
																fill="none"
																viewBox="0 0 24 24"
																stroke="currentColor"
															>
																<path
																	stroke-linecap="round"
																	stroke-linejoin="round"
																	stroke-width="2"
																	d="M19 21V5a2 2 0 00-2-2H7a2 2 0 00-2 2v16m14 0h2m-2 0h-5m-9 0H3m2 0h5M9 7h1m-1 4h1m4-4h1m-1 4h1m-5 10v-5a1 1 0 011-1h2a1 1 0 011 1v5m-4 0h4"
																/>
															</svg>
															Penginapan (Hotel)
														</h4>
														{#if !isEmpReadOnly}
															<button
																type="button"
																class="text-[10px] md:text-xs font-bold  text-[#1B2856] bg-indigo-50 hover:bg-indigo-100 hover:text-[#1B2856] px-2 py-1 rounded-md border border-indigo-200 transition-colors flex items-center gap-1"
																on:click={() => openSplitHotelModal(empId, idx)}
															>
																<svg
																	xmlns="http://www.w3.org/2000/svg"
																	class="h-3 w-3"
																	fill="none"
																	viewBox="0 0 24 24"
																	stroke="currentColor"
																>
																	<path
																		stroke-linecap="round"
																		stroke-linejoin="round"
																		stroke-width="2"
																		d="M17 20h5v-2a3 3 0 00-5.356-1.857M17 20H7m10 0v-2c0-.656-.126-1.283-.356-1.857M7 20H2v-2a3 3 0 015.356-1.857M7 20v-2c0-.656.126-1.283.356-1.857m0 0a5.002 5.002 0 019.288 0M15 7a3 3 0 11-6 0 3 3 0 016 0zm6 3a2 2 0 11-4 0 2 2 0 014 0zM7 10a2 2 0 11-4 0 2 2 0 014 0z"
																	/>
																</svg>
																Bagi Biaya
															</button>
														{/if}
													</div>

													<div class="grid grid-cols-3 gap-3 md:gap-4 w-full">
														<div class="space-y-1.5 col-span-1">
															<Label
																class="text-[10px] md:text-xs font-semibold uppercase text-slate-500 tracking-wider"
															>
																Malam
															</Label>
															<Input
																type="number"
																disabled={isEmpReadOnly}
																bind:value={detail.hotelDays}
																class="h-9 md:h-10 text-sm bg-slate-50 border-slate-200 px-2"
															/>
														</div>
														<div class="space-y-1.5 col-span-2">
															<Label
																class="text-[10px] md:text-xs font-semibold uppercase text-slate-500 tracking-wider"
															>
																Rate per Malam
															</Label>
															<div class="relative">
																<span
																	class="absolute left-2.5 top-2 md:top-2.5 text-slate-400 text-xs md:text-sm"
																>
																	Rp
																</span>
																<Input
																	type="text"
																	disabled={isEmpReadOnly}
																	value={formatInputNumber(detail.hotelRate)}
																	on:input={(e) => updateCost(empId, 'hotelRate', e, idx)}
																	class="pl-8 md:pl-9 h-9 md:h-10 text-sm bg-slate-50 border-slate-200"
																/>
															</div>
														</div>
													</div>

													{#if !detail.hotelFile && !isEmpReadOnly}
														<label
															class="flex flex-col items-center justify-center w-full h-16 border border-dashed border-slate-300 rounded-lg cursor-pointer bg-slate-50 hover:bg-slate-100 hover:border-blue-400 transition-colors group"
														>
															<div
																class="flex flex-col items-center justify-center pt-2 pb-2 pointer-events-none"
															>
																<svg
																	xmlns="http://www.w3.org/2000/svg"
																	class="w-4 h-4 mb-1 text-slate-400 group-hover:text-blue-500 transition-colors"
																	fill="none"
																	viewBox="0 0 24 24"
																	stroke="currentColor"
																>
																	<path
																		stroke-linecap="round"
																		stroke-linejoin="round"
																		stroke-width="2"
																		d="M7 16a4 4 0 01-.88-7.903A5 5 0 1115.9 6L16 6a5 5 0 011 9.9M15 13l-3-3m0 0l-3 3m3-3v12"
																	/>
																</svg>
																<p class="text-[9px] text-slate-500 text-center px-2">
																	<span class="font-semibold text-blue-600">
																		Klik untuk unggah kwitansi hotel
																	</span> atau seret file
																</p>
															</div>
															<input
																type="file"
																class="hidden"
																on:change={(e) =>
																	handleSpecificFileSelect(empId, e, 'hotelFile', idx)}
															/>
														</label>
													{/if}

													{#if detail.hotelFile}
														<div
															class="flex items-center justify-between p-2 mt-2 bg-slate-50 border border-slate-200 rounded-md w-full"
														>
															<span
																class="text-[10px] md:text-xs text-slate-700 truncate mr-2 flex-1"
															>
																{detail.hotelFile.name}
															</span>
															<div class="flex gap-2 shrink-0 text-[10px]">
																<button
																	type="button"
																	class="inline-flex items-center justify-center px-2 py-1 md:px-2.5 md:py-1 bg-blue-50 hover:bg-blue-100 text-blue-700 font-medium rounded-md border border-blue-200 transition-colors"
																	on:click={() => openPreview(detail.hotelFile)}
																>
																	Lihat
																</button>
																{#if !isEmpReadOnly}
																	<button
																		type="button"
																		class="inline-flex items-center justify-center px-2 py-1 md:px-2.5 md:py-1 bg-red-50 hover:bg-red-100 text-red-600 font-medium rounded-md border border-red-200 transition-colors"
																		on:click={() => removeSpecificFile(empId, 'hotelFile', idx)}
																	>
																		Hapus
																	</button>
																{/if}
															</div>
														</div>
													{/if}

													<!-- Extend Penginapan Items -->
													{#if detail.additionalCosts && detail.additionalCosts.length > 0}
														{#each detail.additionalCosts as cost, costIdx}
															{#if cost.name === 'Extend Penginapan'}
																<div
																	class="col-span-1 md:col-span-2 mt-4 relative pt-4 border-t border-slate-200 w-full"
																>
																	<div
																		class="flex justify-between items-center mb-3 min-h-[32px] pr-8 relative"
																	>
																		{#if !isEmpReadOnly}
																			<button
																				type="button"
																				class="absolute -top-1 -right-1 bg-red-100 text-red-600 rounded-full p-1 border border-red-200 hover:bg-red-200 transition-colors shadow-sm z-10"
																				on:click={() => removeAdditionalCost(empId, costIdx, idx)}
																			>
																				<svg
																					xmlns="http://www.w3.org/2000/svg"
																					class="h-3 w-3"
																					viewBox="0 0 20 20"
																					fill="currentColor"
																				>
																					<path
																						fill-rule="evenodd"
																						d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z"
																						clip-rule="evenodd"
																					/>
																				</svg>
																			</button>
																		{/if}
																		<h4
																			class="text-[10px] md:text-xs font-bold uppercase text-blue-600 tracking-wider flex items-center gap-1.5 md:gap-2"
																		>
																			<svg
																				xmlns="http://www.w3.org/2000/svg"
																				class="h-3.5 w-3.5 md:h-4 md:w-4 text-blue-500"
																				fill="none"
																				viewBox="0 0 24 24"
																				stroke="currentColor"
																			>
																				<path
																					stroke-linecap="round"
																					stroke-linejoin="round"
																					stroke-width="2"
																					d="M19 21V5a2 2 0 00-2-2H7a2 2 0 00-2 2v16m14 0h2m-2 0h-5m-9 0H3m2 0h5M9 7h1m-1 4h1m4-4h1m-1 4h1m-5 10v-5a1 1 0 011-1h2a1 1 0 011 1v5m-4 0h4"
																				/>
																			</svg>
																			Extend Penginapan
																		</h4>
																		<div class="flex items-center gap-2">
																			{#if !isEmpReadOnly}
																				<button
																					type="button"
																					class="text-[10px] md:text-xs font-bold  text-[#1B2856] bg-indigo-50 hover:bg-indigo-100 hover:text-[#1B2856] px-2 py-1 rounded-md border border-indigo-200 transition-colors flex items-center gap-1"
																					on:click={() =>
																						openSplitHotelModal(empId, idx, true, costIdx)}
																				>
																					<svg
																						xmlns="http://www.w3.org/2000/svg"
																						class="h-3 w-3"
																						fill="none"
																						viewBox="0 0 24 24"
																						stroke="currentColor"
																					>
																						<path
																							stroke-linecap="round"
																							stroke-linejoin="round"
																							stroke-width="2"
																							d="M17 20h5v-2a3 3 0 00-5.356-1.857M17 20H7m10 0v-2c0-.656-.126-1.283-.356-1.857M7 20H2v-2a3 3 0 015.356-1.857M7 20v-2c0-.656.126-1.283.356-1.857m0 0a5.002 5.002 0 019.288 0M15 7a3 3 0 11-6 0 3 3 0 016 0zm6 3a2 2 0 11-4 0 2 2 0 014 0zM7 10a2 2 0 11-4 0 2 2 0 014 0z"
																						/>
																					</svg>
																					Bagi Biaya
																				</button>
																			{/if}
																			{#if !cost.file && !isEmpReadOnly}
																				<label
																					class="cursor-pointer inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md bg-blue-50 text-blue-700 border border-blue-200 text-[10px] font-bold  hover:bg-blue-100 transition-colors shadow-sm"
																				>
																					<svg
																						xmlns="http://www.w3.org/2000/svg"
																						class="h-3.5 w-3.5"
																						fill="none"
																						viewBox="0 0 24 24"
																						stroke="currentColor"
																					>
																						<path
																							stroke-linecap="round"
																							stroke-linejoin="round"
																							stroke-width="2"
																							d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-8l-4-4m0 0L8 8m4-4v12"
																						/>
																					</svg>
																					Kwitansi
																					<input
																						type="file"
																						class="hidden"
																						on:change={(e) =>
																							handleAdditionalFileSelect(empId, e, costIdx, idx)}
																					/>
																				</label>
																			{/if}
																		</div>
																	</div>

																	<div
																		class="space-y-2 p-3 border border-slate-100 bg-slate-50 rounded-lg"
																	>
																		<div class="grid grid-cols-3 gap-3 md:gap-4 w-full">
																			<div class="space-y-1.5 col-span-1">
																				<Label
																					class="text-[10px] md:text-xs font-semibold uppercase text-slate-500 tracking-wider block"
																				>
																					Malam
																				</Label>
																				<Input
																					type="number"
																					disabled={isEmpReadOnly}
																					bind:value={detail.additionalCosts[costIdx].hotelDays}
																					on:input={(e) =>
																						updateExtendPenginapanCost(
																							empId,
																							costIdx,
																							'hotelDays',
																							e,
																							idx
																						)}
																					class="h-9 md:h-10 text-sm bg-white border-slate-200 px-2"
																				/>
																			</div>
																			<div class="space-y-1.5 col-span-2">
																				<Label
																					class="text-[10px] md:text-xs font-semibold uppercase text-slate-500 tracking-wider block"
																				>
																					Rate per Malam
																				</Label>
																				<div class="relative">
																					<span
																						class="absolute left-2.5 top-2 md:top-2.5 text-slate-400 text-xs md:text-sm"
																					>
																						Rp
																					</span>
																					<Input
																						type="text"
																						disabled={isEmpReadOnly}
																						value={formatInputNumber(cost.hotelRate)}
																						on:input={(e) =>
																							updateExtendPenginapanCost(
																								empId,
																								costIdx,
																								'hotelRate',
																								e,
																								idx
																							)}
																						class="pl-8 md:pl-9 h-9 md:h-10 text-sm bg-white border-slate-200 focus:bg-white"
																					/>
																				</div>
																			</div>
																		</div>

																		{#if cost.file}
																			<div class="mt-3">
																				<div
																					class="flex items-center justify-between p-2 bg-white border border-slate-200 rounded-md shadow-sm"
																				>
																					<div class="flex items-center gap-2 min-w-0 flex-1">
																						<svg
																							xmlns="http://www.w3.org/2000/svg"
																							class="h-4 w-4 text-blue-500 shrink-0"
																							fill="none"
																							viewBox="0 0 24 24"
																							stroke="currentColor"
																						>
																							<path
																								stroke-linecap="round"
																								stroke-linejoin="round"
																								stroke-width="2"
																								d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z"
																							/>
																						</svg>
																						<span
																							class="text-[10px] md:text-xs text-slate-700 truncate"
																						>
																							{cost.file.name}
																						</span>
																					</div>
																					<div class="flex gap-1.5 shrink-0 ml-2">
																						<button
																							type="button"
																							class="inline-flex items-center justify-center px-2 py-1 text-[10px] font-bold  bg-blue-50 hover:bg-blue-100 text-blue-700 rounded border border-blue-200 transition-colors"
																							on:click={() => openPreview(cost.file)}
																						>
																							Lihat
																						</button>
																						{#if !isEmpReadOnly}
																							<button
																								type="button"
																								class="inline-flex items-center justify-center px-2 py-1 text-[10px] font-bold  bg-red-50 hover:bg-red-100 text-red-600 rounded border border-red-200 transition-colors"
																								on:click={() =>
																									removeAdditionalFile(empId, costIdx, idx)}
																							>
																								Hapus
																							</button>
																						{/if}
																					</div>
																				</div>
																			</div>
																		{/if}
																	</div>
																</div>
															{/if}
														{/each}
													{/if}

													{#if !isEmpReadOnly}
														<button
															type="button"
															class="mt-3 w-full flex items-center justify-center gap-1.5 px-3 py-2 rounded-md bg-blue-50 text-blue-700 border border-blue-200 text-xs font-bold  hover:bg-blue-100 transition-colors shadow-sm"
															on:click={() => addExtendPenginapan(empId, idx)}
														>
															<svg
																xmlns="http://www.w3.org/2000/svg"
																class="h-4 w-4"
																viewBox="0 0 20 20"
																fill="currentColor"
															>
																<path
																	fill-rule="evenodd"
																	d="M10 3a1 1 0 011 1v5h5a1 1 0 110 2h-5v5a1 1 0 11-2 0v-5H4a1 1 0 110-2h5V4a1 1 0 011-1z"
																	clip-rule="evenodd"
																/>
															</svg>
															Extend Penginapan
														</button>
													{/if}
												</div>

												<!-- Lumpsum atau At Cost -->
												<div
													class="col-span-1 md:col-span-2 p-3 md:p-4 bg-white rounded-xl border border-slate-200 shadow-sm space-y-3 w-full"
												>
													<div
														class="flex flex-col sm:flex-row sm:items-center justify-between gap-2 pb-2 border-b border-slate-100"
													>
														<h4
															class="text-xs md:text-sm font-semibold text-slate-700 flex items-center gap-1.5"
														>
															<svg
																xmlns="http://www.w3.org/2000/svg"
																class="h-3.5 w-3.5 md:h-4 md:w-4 text-blue-500"
																fill="none"
																viewBox="0 0 24 24"
																stroke="currentColor"
															>
																<path
																	stroke-linecap="round"
																	stroke-linejoin="round"
																	stroke-width="2"
																	d="M8 7h12m0 0l-4-4m4 4l-4 4m0 6H4m0 0l4 4m-4-4l4-4"
																/>
															</svg>
															{isRegionalAtCost(detail) ? 'At Cost' : 'Lumpsum'}
														</h4>
														<div class="flex items-center gap-2 flex-wrap">
															<div
																class="inline-flex rounded-lg border border-slate-200 bg-slate-100/80 p-0.5"
															>
																<button
																	type="button"
																	disabled={isEmpReadOnly}
																	on:click={() => setRegionalTransportType(empId, idx, 'lumpsum')}
																	class="rounded-md px-2.5 py-1 text-[11px] font-semibold transition-colors cursor-pointer {!isRegionalAtCost(
																		detail
																	)
																		? 'bg-white text-[#1B2856] shadow-xs'
																		: 'text-slate-600 hover:text-slate-900'} disabled:cursor-not-allowed"
																>
																	Lumpsum
																</button>
																<button
																	type="button"
																	disabled={isEmpReadOnly}
																	on:click={() => setRegionalTransportType(empId, idx, 'at_cost')}
																	class="rounded-md px-2.5 py-1 text-[11px] font-semibold transition-colors cursor-pointer {isRegionalAtCost(
																		detail
																	)
																		? 'bg-white text-[#1B2856] shadow-xs'
																		: 'text-slate-600 hover:text-slate-900'} disabled:cursor-not-allowed"
																>
																	At Cost
																</button>
															</div>
															{#if isRegionalAtCost(detail) && !isEmpReadOnly}
																<Button
																	size="sm"
																	class="h-7 px-3 text-xs font-medium bg-[#1B2856] hover:bg-[#131D42] text-white transition-colors rounded-lg flex items-center gap-1"
																	on:click={() => addRegionalCost(empId, idx)}
																>
																	+ Tambah Biaya
																</Button>
															{/if}
														</div>
													</div>

													{#if !isRegionalAtCost(detail)}
														<div class="space-y-1.5 w-full">
															<Label
																class="text-[10px] md:text-xs font-semibold uppercase text-slate-500 tracking-wider"
															>
																Total Biaya Lumpsum (Opsional)
															</Label>
															<div class="relative">
																<span
																	class="absolute left-2.5 top-2 md:top-2.5 text-slate-400 text-xs md:text-sm"
																>
																	Rp
																</span>
																<Input
																	type="text"
																	disabled={isEmpReadOnly}
																	value={formatInputNumber(detail.transportAmount)}
																	on:input={(e) => updateCost(empId, 'transportAmount', e, idx)}
																	class="pl-8 md:pl-9 h-9 md:h-10 text-sm bg-slate-50 border-slate-200"
																/>
															</div>
														</div>

														{#if !detail.transportFile && !isEmpReadOnly}
															<label
																class="flex flex-col items-center justify-center w-full h-14 border border-dashed border-slate-300 rounded-lg cursor-pointer bg-slate-50 hover:bg-slate-100 hover:border-blue-400 transition-colors group"
															>
																<div
																	class="flex flex-col items-center justify-center py-1 pointer-events-none"
																>
																	<svg
																		xmlns="http://www.w3.org/2000/svg"
																		class="w-4 h-4 mb-0.5 text-slate-400 group-hover:text-blue-500 transition-colors"
																		fill="none"
																		viewBox="0 0 24 24"
																		stroke="currentColor"
																	>
																		<path
																			stroke-linecap="round"
																			stroke-linejoin="round"
																			stroke-width="2"
																			d="M7 16a4 4 0 01-.88-7.903A5 5 0 1115.9 6L16 6a5 5 0 011 9.9M15 13l-3-3m0 0l-3 3m3-3v12"
																		/>
																	</svg>
																	<p class="text-[9px] text-slate-500 text-center px-2">
																		<span class="font-semibold text-blue-600">
																			Unggah bukti lumpsum (opsional)
																		</span> atau seret berkas
																	</p>
																</div>
																<input
																	type="file"
																	class="hidden"
																	on:change={(e) =>
																		handleSpecificFileSelect(empId, e, 'transportFile', idx)}
																/>
															</label>
														{/if}

														{#if detail.transportFile}
															<div
																class="flex items-center justify-between p-2 mt-2 bg-slate-50 border border-slate-200 rounded-md w-full"
															>
																<span
																	class="text-[10px] md:text-xs text-slate-700 truncate mr-2 flex-1"
																>
																	{detail.transportFile.name}
																</span>
																<div class="flex gap-2 shrink-0 text-[10px]">
																	<button
																		type="button"
																		class="inline-flex items-center justify-center px-2 py-1 md:px-2.5 md:py-1 bg-blue-50 hover:bg-blue-100 text-blue-700 font-medium rounded-md border border-blue-200 transition-colors"
																		on:click={() => openPreview(detail.transportFile)}
																	>
																		Lihat
																	</button>
																	{#if !isEmpReadOnly}
																		<button
																			type="button"
																			class="inline-flex items-center justify-center px-2 py-1 md:px-2.5 md:py-1 bg-red-50 hover:bg-red-100 text-red-600 font-medium rounded-md border border-red-200 transition-colors"
																			on:click={() =>
																				removeSpecificFile(empId, 'transportFile', idx)}
																		>
																			Hapus
																		</button>
																	{/if}
																</div>
															</div>
														{/if}
													{:else}
														<div class="space-y-3">
															{#if detail.additionalCosts && detail.additionalCosts.filter( (c) => isTransportCostItem(c) ).length > 0}
																{#each detail.additionalCosts as cost, costIdx}
																	{#if isTransportCostItem(cost)}
																		<div
																			class="bg-slate-50 p-3 border border-slate-200 rounded-lg relative"
																		>
																			{#if !isEmpReadOnly}
																				<button
																					type="button"
																					aria-label="Hapus biaya transport"
																					class="absolute -top-2 -right-2 bg-red-100 text-red-600 rounded-full p-1 border border-red-200 hover:bg-red-200 transition-colors shadow-sm"
																					on:click={() => removeAdditionalCost(empId, costIdx, idx)}
																				>
																					<svg
																						xmlns="http://www.w3.org/2000/svg"
																						class="h-3 w-3"
																						viewBox="0 0 20 20"
																						fill="currentColor"
																					>
																						<path
																							fill-rule="evenodd"
																							d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z"
																							clip-rule="evenodd"
																						/>
																					</svg>
																				</button>
																			{/if}
																			<div class="grid grid-cols-1 md:grid-cols-2 gap-3">
																				<div class="space-y-1.5">
																					<Label
																						class="text-[10px] font-semibold uppercase text-slate-500 tracking-wider"
																					>
																						Nama Biaya
																					</Label>
																					<Input
																						type="text"
																						disabled={isEmpReadOnly}
																						placeholder="Cth: Taksi Bandara, Sewa Kendaraan, Ojek Online"
																						bind:value={detail.additionalCosts[costIdx].name}
																						class="h-8 text-xs bg-white border-slate-200"
																					/>
																				</div>
																				<div class="space-y-1.5">
																					<Label
																						class="text-[10px] font-semibold uppercase text-slate-500 tracking-wider"
																					>
																						Nominal
																					</Label>
																					<div class="relative">
																						<span
																							class="absolute left-2 top-1.5 text-slate-400 text-xs"
																						>
																							Rp
																						</span>
																						<Input
																							type="text"
																							disabled={isEmpReadOnly}
																							value={formatInputNumber(cost.amount)}
																							on:input={(e) =>
																								updateAdditionalCostAmount(empId, costIdx, e, idx)}
																							class="pl-7 h-8 text-xs bg-white border-slate-200"
																						/>
																					</div>
																				</div>
																				<div
																					class="md:col-span-2 pt-2 border-t border-slate-200/70"
																				>
																					<span
																						class="block text-[10px] font-semibold uppercase text-slate-500 tracking-wider mb-2"
																					>
																						Kwitansi / Bukti (PDF/Gambar)
																					</span>
																					{#if !cost.file}
																						{#if !isEmpReadOnly}
																							<label
																								class="flex flex-col items-center justify-center w-full h-12 border border-dashed border-slate-300 rounded-lg cursor-pointer bg-white hover:bg-slate-50 hover:border-blue-400 transition-colors group"
																							>
																								<p class="text-[10px] text-slate-500">
																									<span class="font-semibold text-blue-600">
																										Klik unggah bukti
																									</span> atau seret berkas
																								</p>
																								<input
																									type="file"
																									class="hidden"
																									on:change={(e) =>
																										handleAdditionalFileSelect(
																											empId,
																											e,
																											costIdx,
																											idx
																										)}
																								/>
																							</label>
																						{/if}
																					{:else}
																						<div
																							class="flex items-center gap-2 bg-white p-2 rounded border border-slate-200 w-full"
																						>
																							<span
																								class="text-[10px] text-slate-700 truncate flex-1"
																							>
																								{cost.file.name}
																							</span>
																							<div class="flex gap-2 shrink-0 text-[10px]">
																								<button
																									type="button"
																									class="inline-flex items-center justify-center px-2 py-1 bg-blue-50 hover:bg-blue-100 text-blue-700 font-medium rounded-md border border-blue-200 transition-colors"
																									on:click={() => openPreview(cost.file)}
																								>
																									Lihat
																								</button>
																								{#if !isEmpReadOnly}
																									<button
																										type="button"
																										class="inline-flex items-center justify-center px-2 py-1 bg-red-50 hover:bg-red-100 text-red-600 font-medium rounded-md border border-red-200 transition-colors"
																										on:click={() =>
																											removeAdditionalFile(empId, costIdx, idx)}
																									>
																										Hapus
																									</button>
																								{/if}
																							</div>
																						</div>
																					{/if}
																				</div>
																			</div>
																		</div>
																	{/if}
																{/each}
																<div
																	class="text-right text-xs font-mono font-medium text-slate-600 pt-1"
																>
																	Subtotal At Cost: <span class="text-slate-900">
																		{formatCurrency(sumRegionalAddCosts(detail))}
																	</span>
																</div>
															{:else}
																<div
																	class="text-center p-4 border border-dashed border-slate-300 rounded-lg text-xs text-slate-500"
																>
																	Belum ada rincian biaya At Cost. Klik <b>+ Tambah Biaya</b> untuk menambahkan.
																</div>
															{/if}
														</div>
													{/if}
												</div>

												<!-- Uang Representasi Otomatis (Khusus Pimpinan / Eselon I & II — SBM 28.2) -->
												{#if getAutoRepresentationInfo(empRecord)}
													{@const autoRep = getAutoRepresentationInfo(empRecord)}
													<div
														class="col-span-1 md:col-span-2 p-3 md:p-4 bg-blue-50/50 rounded-xl border border-blue-100 space-y-2.5 w-full"
													>
														<div class="flex flex-wrap justify-between items-center gap-2 border-b border-blue-200 pb-2">
															<h4 class="text-xs md:text-sm font-semibold text-blue-800">
																Uang Representasi Pimpinan (SBM 28.2)
															</h4>
															<span class="text-base md:text-lg font-bold text-blue-700 font-mono">
																{formatCurrency(autoRep.total)}
															</span>
														</div>
														<div class="bg-white p-3 rounded-lg border border-blue-100 shadow-xs">
															<div class="flex flex-wrap sm:flex-nowrap items-center gap-3 text-xs text-slate-600">
																<div class="flex-1 min-w-0 pr-3 sm:border-r border-slate-100">
																	<span class="block text-[9px]  text-slate-400 font-semibold mb-0.5">
																		Kategori Pejabat (Otomatis)
																	</span>
																	<span class="font-semibold text-slate-800 block truncate">
																		{autoRep.label}
																	</span>
																</div>
																<div class="flex-none pr-3 sm:border-r border-slate-100">
																	<span class="block text-[9px]  text-slate-400 font-semibold mb-0.5">
																		Durasi
																	</span>
																	<span class="font-medium whitespace-nowrap">{autoRep.days} Hari</span>
																</div>
																<div class="flex-none">
																	<span class="block text-[9px]  text-slate-400 font-semibold mb-0.5">
																		Tarif SBM
																	</span>
																	<span class="font-medium font-mono whitespace-nowrap">
																		{formatCurrency(autoRep.rate)}
																		<span class="text-[9px] font-sans text-slate-400 font-normal">/ hari</span>
																	</span>
																</div>
															</div>
														</div>
													</div>
												{/if}

												<!-- Administrasi SPM & DRPP (Sinkron ke Laporan Keuangan .xlsx) -->
												{#if financeMetaByRecord[empId]}
													{@const isMetaReadOnly = !canEditFinanceMeta(empRecord)}
													<div
														class="col-span-1 md:col-span-2 rounded-xl border border-slate-200 bg-white p-4 shadow-xs space-y-3"
													>
														<div
															class="flex flex-col sm:flex-row sm:items-center justify-between gap-2 pb-2 border-b border-slate-100"
														>
															<div>
																<h4 class="text-xs md:text-sm font-bold text-slate-800">
																	Administrasi SPM &amp; DRPP
																</h4>
																<p class="text-[11px] text-slate-500 mt-0.5">
																	Dapat diisi oleh Admin, Tim Keuangan, Kasubag, atau Staf yang
																	ditugaskan — otomatis masuk ke Laporan Perjadin (.xlsx).
																</p>
															</div>
															{#if !isMetaReadOnly}
																<button
																	type="button"
																	disabled={savingFinanceMetaId === empId}
																	on:click={() => saveFinanceMetaForRecord(empRecord, false)}
																	class="inline-flex items-center justify-center rounded-lg bg-[#1B2856] hover:bg-[#131D42] px-3.5 py-1.5 text-xs font-semibold text-white transition-colors cursor-pointer disabled:opacity-60 shrink-0"
																>
																	{savingFinanceMetaId === empId
																		? 'Menyimpan...'
																		: 'Simpan SPM & DRPP'}
																</button>
															{/if}
														</div>
														<div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
															<div class="space-y-1">
																<Label class="text-[11px] font-semibold text-slate-600">
																	Nomor SPM
																</Label>
																<input
																	type="text"
																	disabled={isMetaReadOnly}
																	bind:value={financeMetaByRecord[empId].spmNumber}
																	placeholder="Contoh: 00142/SPM/2026"
																	class="w-full h-9 rounded-lg border border-slate-200 bg-slate-50/70 px-3 text-xs font-medium text-slate-900 focus:bg-white focus:border-[#FF7A1A] outline-none disabled:opacity-60"
																/>
															</div>
															<div class="space-y-1">
																<Label class="text-[11px] font-semibold text-slate-600">
																	Tanggal SPM
																</Label>
																<input
																	type="date"
																	disabled={isMetaReadOnly}
																	bind:value={financeMetaByRecord[empId].spmDate}
																	class="w-full h-9 rounded-lg border border-slate-200 bg-slate-50/70 px-3 text-xs font-medium text-slate-900 focus:bg-white focus:border-[#FF7A1A] outline-none disabled:opacity-60"
																/>
															</div>
															<div class="space-y-1">
																<Label class="text-[11px] font-semibold text-slate-600">
																	Nomor DRPP
																</Label>
																<input
																	type="text"
																	disabled={isMetaReadOnly}
																	bind:value={financeMetaByRecord[empId].drppNumber}
																	placeholder="Contoh: DRPP-001/SETJEN/2026"
																	class="w-full h-9 rounded-lg border border-slate-200 bg-slate-50/70 px-3 text-xs font-medium text-slate-900 focus:bg-white focus:border-[#FF7A1A] outline-none disabled:opacity-60"
																/>
															</div>
														</div>
													</div>
												{/if}

												<!-- Total Keseluruhan Biaya -->
												<div class="mt-6 pt-4 border-t border-slate-200">
													<div
														class="flex flex-col sm:flex-row justify-between items-start sm:items-center gap-2 bg-blue-50/80 p-4 rounded-xl border border-blue-100 shadow-sm"
													>
														<div class="flex items-center gap-3">
															<div class="p-2.5 bg-blue-100 text-blue-600 rounded-lg">
																<svg
																	xmlns="http://www.w3.org/2000/svg"
																	class="h-6 w-6"
																	fill="none"
																	viewBox="0 0 24 24"
																	stroke="currentColor"
																>
																	<path
																		stroke-linecap="round"
																		stroke-linejoin="round"
																		stroke-width="2"
																		d="M17 9V7a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2m2 4h10a2 2 0 002-2v-6a2 2 0 00-2-2H9a2 2 0 00-2 2v6a2 2 0 002 2zm7-5a2 2 0 11-4 0 2 2 0 014 0z"
																	/>
																</svg>
															</div>
															<div>
																<h4 class="text-sm font-bold text-slate-800">
																	Total Biaya Perjalanan Dinas
																</h4>
																<p class="text-[10px] text-slate-500 font-medium">
																	Akumulasi seluruh komponen biaya semua lokasi
																</p>
															</div>
														</div>
														<div class="mt-2 sm:mt-0 text-left sm:text-right w-full sm:w-auto">
															<span
																class="block text-2xl md:text-3xl font-semibold text-blue-700 tracking-tight"
															>
																{formatCurrency(localCosts[empId].totalCost)}
															</span>
														</div>
													</div>
												</div>
											{/if}
										{/each}
									</div>
								{/if}
							</div>
						{/if}
					{/each}

					{#if recordsList.some((r) => canEditEmployeeRincian(r))}
						<div
							class="bg-slate-50 border-t border-slate-100 p-4 sm:p-6 mt-8 -mx-4 sm:-mx-6 md:-mx-8 -mb-4 sm:-mb-6 md:-mb-8 flex flex-col sm:flex-row justify-end gap-3 rounded-b-xl"
						>
							<Button
								variant="outline"
								size="lg"
								disabled={$loadingStore}
								class="border-indigo-200 text-[#1B2856] hover:bg-indigo-50 px-6 w-full sm:w-auto"
								on:click={saveDraftRincian}
							>
								Simpan Draf
							</Button>
							<Button
								size="lg"
								disabled={$loadingStore}
								class="bg-[#1B2856] hover:bg-[#131D42] text-white px-7 w-full sm:w-auto"
								on:click={submitRincian}
							>
								Simpan Rincian Biaya
							</Button>
						</div>
					{/if}
				</div>
			</div>
		{/if}
	{/if}
</div>

<!-- Konfirmasi Hapus Biaya Pimpinan -->
<ConfirmationModal
	bind:open={isDeletePimpinanOpen}
	title="Hapus Rincian Biaya & Laporan Pimpinan?"
	description="Data rincian biaya, uang representasi, dan laporan milik {deletePimpinanTarget?.employee?.name || 'Pimpinan'} pada SPD ini akan dihapus. Data staf/pendamping tetap aman."
	confirmText={deletingPimpinan ? 'Menghapus...' : 'Ya, Hapus Biaya Pimpinan'}
	cancelText="Batal"
	variant="danger"
	onConfirm={confirmDeletePimpinan}
/>

<!-- Split Hotel Modal -->
<Dialog
	open={showSplitHotelModal}
	on:close={() => (showSplitHotelModal = false)}
	class="w-[90vw] max-w-lg p-0 overflow-hidden rounded-2xl shadow-[0_8px_24px_rgba(28,25,23,0.10)] border-0"
>
	<div class="flex flex-col bg-white">
		<div class="px-6 py-4 border-b border-slate-100 bg-slate-50/50">
			<h3 class="text-lg font-bold text-slate-800 flex items-center gap-2">
				<svg
					xmlns="http://www.w3.org/2000/svg"
					class="h-5 w-5 text-[#1B2856]"
					fill="none"
					viewBox="0 0 24 24"
					stroke="currentColor"
				>
					<path
						stroke-linecap="round"
						stroke-linejoin="round"
						stroke-width="2"
						d="M17 20h5v-2a3 3 0 00-5.356-1.857M17 20H7m10 0v-2c0-.656-.126-1.283-.356-1.857M7 20H2v-2a3 3 0 015.356-1.857M7 20v-2c0-.656.126-1.283.356-1.857m0 0a5.002 5.002 0 019.288 0M15 7a3 3 0 11-6 0 3 3 0 016 0zm6 3a2 2 0 11-4 0 2 2 0 014 0zM7 10a2 2 0 11-4 0 2 2 0 014 0z"
					/>
				</svg>
				Bagi Biaya Kamar
			</h3>
			<p class="text-xs text-slate-500 mt-1">
				Kalkulator otomatis untuk membagi biaya penginapan secara merata.
			</p>
		</div>

		<div class="p-6 space-y-6">
			<!-- Inputs for total cost -->
			<div class="grid grid-cols-3 gap-4">
				<div class="col-span-1 space-y-1.5">
					<Label class="text-xs font-semibold uppercase text-slate-500 tracking-wider">
						Durasi (Malam)
					</Label>
					<Input
						type="number"
						bind:value={splitHotelData.days}
						class="bg-slate-50 border-slate-200"
						min="1"
					/>
				</div>
				<div class="col-span-2 space-y-1.5">
					<Label class="text-xs font-semibold uppercase text-slate-500 tracking-wider">
						Total Tagihan (Rp)
					</Label>
					<div class="relative">
						<span class="absolute left-3 top-2.5 text-slate-400 text-sm">Rp</span>
						<Input
							type="text"
							value={formatInputNumber(splitHotelData.totalBill)}
							on:input={(e) => {
								const target = Object(e.target);
								const raw = (target.value || '').replace(/[^0-9]/g, '');
								splitHotelData.totalBill = parseInt(raw, 10) || 0;
							}}
							class="pl-9 bg-white border-slate-200 font-semibold"
						/>
					</div>
				</div>
			</div>

			<!-- Select employees to share with -->
			<div class="space-y-3">
				<Label class="text-xs font-semibold uppercase text-slate-500 tracking-wider">
					Bagikan Dengan ({splitHotelData.selectedEmpIds.length} orang dipilih)
				</Label>
				<div
					class="bg-slate-50 border border-slate-200 rounded-xl overflow-hidden max-h-48 overflow-y-auto custom-scrollbar"
				>
					{#each recordsList as emp (emp.id)}
						<label
							class="flex items-center gap-3 p-3 border-b border-slate-100 last:border-0 hover:bg-slate-100/50 cursor-pointer transition-colors"
						>
							<div class="relative flex items-start">
								<div class="flex items-center h-5">
									<input
										type="checkbox"
										class="w-4 h-4 rounded border-slate-300 text-[#1B2856] focus:ring-indigo-600 cursor-pointer transition-colors"
										checked={splitHotelData.selectedEmpIds.includes(emp.id)}
										on:change={() => toggleSplitEmp(emp.id)}
									/>
								</div>
							</div>
							<div class="flex-1 min-w-0">
								<div class="text-sm font-semibold text-slate-800 truncate">
									{emp.employee?.name || 'Petugas'}
								</div>
								<div class="text-xs text-slate-500 truncate">{emp.employee?.nip || '-'}</div>
							</div>
						</label>
					{/each}
				</div>
			</div>

			<!-- Preview Calculation -->
			<div
				class="bg-indigo-50 border border-indigo-100 rounded-xl p-4 flex justify-between items-center"
			>
				<div>
					<div class="text-xs font-bold uppercase text-indigo-500 tracking-wider mb-0.5">
						Total per Orang
					</div>
					<div class="text-sm text-slate-600 font-medium">
						{splitHotelData.selectedEmpIds.length} Orang
					</div>
				</div>
				<div class="text-right">
					<div class="text-xl font-bold text-[#1B2856]">
						{formatCurrency(
							splitHotelData.selectedEmpIds.length > 0
								? splitHotelData.totalBill / splitHotelData.selectedEmpIds.length
								: 0
						)}
					</div>
				</div>
			</div>
		</div>

		<div class="px-6 py-4 bg-slate-50 border-t border-slate-100 flex justify-end gap-3">
			<Button
				variant="outline"
				class="border-slate-200 text-slate-600 hover:bg-slate-100"
				on:click={() => (showSplitHotelModal = false)}
			>
				Batal
			</Button>
			<Button class="bg-[#1B2856] hover:bg-[#131D42] text-white" on:click={applySplitHotel}>
				Terapkan Pembagian
			</Button>
		</div>
	</div>
</Dialog>

<!-- Document Preview Modal -->
<Dialog
	open={isPreviewOpen}
	hideCloseButton={true}
	on:close={() => (isPreviewOpen = false)}
	class="!w-[95vw] md:!w-[90vw] !max-w-6xl !h-[90vh] md:!h-[85vh] !p-0 overflow-hidden rounded-xl shadow-[0_8px_24px_rgba(28,25,23,0.10)] z-[60]"
>
	<div class="h-full flex flex-col">
		<div
			class="flex items-center justify-between px-4 md:px-6 py-3 md:py-4 border-b border-slate-100 bg-slate-50/50 flex-none"
		>
			<div class="flex flex-col min-w-0 pr-4">
				<h3 class="text-base md:text-lg font-bold text-slate-800 tracking-tight truncate">
					Pratinjau Dokumen
				</h3>
				{#if previewFile}
					<p
						class="text-[10px] md:text-xs text-slate-500 truncate max-w-[200px] sm:max-w-xs md:max-w-md"
						title={getDisplayName(previewFile.name)}
					>
						{getDisplayName(previewFile.name)}
					</p>
				{/if}
			</div>
			<button
				type="button"
				class="p-2 -mr-2 text-slate-400 hover:text-red-500 hover:bg-slate-100 rounded-full transition-colors flex-shrink-0"
				on:click={() => (isPreviewOpen = false)}
			>
				<svg
					xmlns="http://www.w3.org/2000/svg"
					class="h-5 w-5 md:h-6 md:w-6"
					fill="none"
					viewBox="0 0 24 24"
					stroke="currentColor"
				>
					<path
						stroke-linecap="round"
						stroke-linejoin="round"
						stroke-width="2"
						d="M6 18L18 6M6 6l12 12"
					/>
				</svg>
			</button>
		</div>

		<div class="flex-1 overflow-hidden bg-slate-100 relative p-0">
			{#if previewFile}
				<DocumentViewer
					url={previewFile.data ||
						(previewFile.path ? '/uploads/' + previewFile.path.replace(/^\/?uploads\//, '') : '')}
					type={previewFile.type.startsWith('image/')
						? 'image'
						: previewFile.type === 'application/pdf'
							? 'pdf'
							: 'docx'}
					filename={previewFile.name}
				/>
			{/if}
		</div>
	</div>
</Dialog>
