export function TouchMode() {
	return (
		<label id="touchControl" hidden>
			タッチ操作
			<select id="touchMode" defaultValue="pad">
				<option value="pad">トラックパッド</option>
				<option value="direct">直接タッチ</option>
			</select>
		</label>
	);
}
