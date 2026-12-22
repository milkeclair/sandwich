interface Row {
	time: number;
	line: string;
}

const rows: Row[] = [];

export const history = {
	rows,
	bytes: 0,
	listeners: new Set<() => void>(),
};
