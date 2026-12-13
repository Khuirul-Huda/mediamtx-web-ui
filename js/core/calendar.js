// Month arithmetic for the calendar, free of the DOM so it can be tested directly.

const FIRST_DAY_OF_MONTH = 1;

/**
 * The first day of the month `months` away from the month of `date` (negative goes back).
 * It lands on the 1st on purpose: keeping the day of the month would carry Jan 31 + 1 month
 * past the end of February and into March.
 */
export function shiftMonth(date, months) {
    return new Date(date.getFullYear(), date.getMonth() + months, FIRST_DAY_OF_MONTH);
}
