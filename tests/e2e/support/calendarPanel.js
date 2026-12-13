// The month calendar and the manual date range under it.
export class CalendarPanel {
    constructor(page) {
        this.monthLabel = page.locator('#currentMonthYear');
        this.grid = page.locator('#calendarGrid');
        this.previousMonthButton = page.locator('#prevMonth');
        this.nextMonthButton = page.locator('#nextMonth');
        this.rangeStart = page.locator('#filterStart');
        this.rangeEnd = page.locator('#filterEnd');
        this.applyFilterButton = page.getByRole('button', { name: 'Apply Filter' });
        this.resetToTodayButton = page.getByRole('button', { name: 'Reset to Today' });
    }

    day(dayOfMonth) {
        return this.grid.getByText(String(dayOfMonth), { exact: true });
    }
}
