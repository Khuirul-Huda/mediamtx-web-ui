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

// Set today's date
export function setToday() {
    const now = new Date();
    setFilterDates(dayBounds(now));
    appState.selectedDate = now;
    renderCalendar();

    if (channelStore.current) {
        fetchRecordings();
    }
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
        
        el.onclick = () => {
            appState.selectedDate = new Date(year, month, day);
            setFilterDates(dayBounds(appState.selectedDate));
            renderCalendar();

            if (channelStore.current) {
                fetchRecordings();
            }
        };
        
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
