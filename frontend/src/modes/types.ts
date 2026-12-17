/** Props every mode component receives from the application shell. */
export interface ModeProps {
  /** True while the mode's tab is selected. Hidden modes stay mounted but must ignore the keyboard. */
  active: boolean;
}
