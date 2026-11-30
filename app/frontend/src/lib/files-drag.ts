// What is dragged between the two panels of the file manager: the side it was taken from and the names (in the folder that side shows).
export const DRAG_TYPE = 'application/x-linager-files';

export interface DragPayload {
  side: 'main' | 'peer';
  names: string[];
}
