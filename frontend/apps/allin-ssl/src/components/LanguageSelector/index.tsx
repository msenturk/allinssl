import { defineComponent } from 'vue'
import { NDropdown, NIcon } from 'naive-ui'
import { GlobeOutline } from '@vicons/ionicons5'
import { locale, localeOptions } from '@locales/index'

export default defineComponent({
	name: 'LanguageSelector',
	setup() {
		const handleSelect = (key: string) => {
			locale.value = key
		}

		return () => (
			<NDropdown
				trigger="click"
				options={localeOptions.value.map(opt => ({
					label: opt.label,
					key: opt.value,
				}))}
				onSelect={handleSelect}
			>
				<div class="flex items-center gap-1 cursor-pointer px-2 py-1 hover:opacity-80 transition-opacity">
					<NIcon size={18}>
						<GlobeOutline />
					</NIcon>
					<span class="text-sm">
						{localeOptions.value.find(opt => opt.value === locale.value)?.label || 'English'}
					</span>
				</div>
			</NDropdown>
		)
	},
})
