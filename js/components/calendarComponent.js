// ============================================
// Calendar Component
// ============================================

import DOM from '../config/domElements.js';
import appState from '../state/appState.js';
import channelStore from '../state/channels.js';
import { shiftMonth } from '../core/calendar.js';
import { dayBounds, toInputValue } from '../core/dateRange.js';
import { fetchRecordings } from '../services/recordingService.js';

// Show a range in the two date-time fields
export function setFilterDates({ start, end }) {
    DOM.filterStart.value = toInputValue(start);
    DOM.filterEnd.value = toInputValue(end);
}

// Show a day as the selected one, with its whole span in the date fields. Asks for nothing:
// the page uses this alone at startup, where it loads the recordings once everything is ready.
export function showDay(date) {
    appState.selectedDate = date;
    setFilterDates(dayBounds(date));
    renderCalendar();
}

// What a person means by picking a day: show it and list its recordings
export function selectDay(date) {
    showDay(date);

    if (channelStore.current) {
        fetchRecordings();
    }
}

export function selectToday() {
    selectDay(new Date());
}

// Render calendar
export function renderCalendar() {
    if (!DOM.calendarGrid || !DOM.currentMonthYear) return;
    
    DOM.calendarGrid.innerHTML = '';
    
    const year = appState.currentCalendarDate.getFullYear();
    const month = appState.currentCalendarDate.getMonth();
    
    DOM.currentMonthYear.innerText = new Date(year, month).toLocaleString('default', {
        month: 'long',
        year: 'numeric'
    });
    
    const firstDay = new Date(year, month, 1).getDay();
    const daysInMonth = new Date(year, month + 1, 0).getDate();
    
    // Empty slots
    for (let i = 0; i < firstDay; i++) {
        const el = document.createElement('div');
        el.className = 'calendar-day empty';
        DOM.calendarGrid.appendChild(el);
    }
    
    // Days
    for (let day = 1; day <= daysInMonth; day++) {
        const el = document.createElement('div');
        el.className = 'calendar-day';
        el.innerText = day;
        
        // Check if Today
        const today = new Date();
        if (day === today.getDate() && month === today.getMonth() && year === today.getFullYear()) {
            el.classList.add('today');
        }
        
        // Check if Selected
        if (day === appState.selectedDate.getDate() && 
            month === appState.selectedDate.getMonth() && 
            year === appState.selectedDate.getFullYear()) {
            el.classList.add('active');
        }
        
        el.onclick = () => selectDay(new Date(year, month, day));
        
        DOM.calendarGrid.appendChild(el);
    }
}

const ONE_MONTH_BACK = -1;
const ONE_MONTH_FORWARD = 1;

function showMonthShiftedBy(months) {
    appState.currentCalendarDate = shiftMonth(appState.currentCalendarDate, months);
    renderCalendar();
}

// Navigate to previous month
export function prevMonth() {
    showMonthShiftedBy(ONE_MONTH_BACK);
}

// Navigate to next month
export function nextMonth() {
    showMonthShiftedBy(ONE_MONTH_FORWARD);
}

// Initialize calendar event listeners
export function initCalendar() {
    if (DOM.prevMonth) {
        DOM.prevMonth.onclick = prevMonth;
    }
    
    if (DOM.nextMonth) {
        DOM.nextMonth.onclick = nextMonth;
    }
}
