export type Guest = {
  id: number;
  full_name: string;
  phone: string;
  room_number: string;
  check_in: string;
  check_out: string;
  note: string;
  created_at: string;
  updated_at: string;
};

export type GuestForm = {
  full_name: string;
  phone: string;
  room_number: string;
  check_in: string;
  check_out: string;
  note: string;
};

export const emptyGuestForm = (): GuestForm => ({
  full_name: "",
  phone: "",
  room_number: "",
  check_in: "",
  check_out: "",
  note: "",
});
