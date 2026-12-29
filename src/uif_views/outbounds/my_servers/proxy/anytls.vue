<template>
  <el-form label-width="150px">
    <el-row :gutter="5">
      <el-col
        v-if="!uif.pannel.isClient"
        :xs="24"
        :sm="12"
        :md="8"
        :lg="8"
        :xl="8"
      >
        <el-form-item label="用户密码">
          <el-input
            v-model="outbound_obj.setting.users[0]['password']"
            placeholder="必填"
          />
        </el-form-item>
      </el-col>

      <el-col
        v-if="uif.pannel.isClient"
        :xs="24"
        :sm="12"
        :md="8"
        :lg="8"
        :xl="8"
      >
        <el-form-item label="用户密码">
          <el-input
            v-model="outbound_obj.setting.password"
            placeholder="必填"
          />
        </el-form-item>
      </el-col>

      <el-col
        v-if="!uif.pannel.isClient"
        :xs="24"
        :sm="12"
        :md="8"
        :lg="8"
        :xl="8"
      >
        <el-form-item label="空闲会话检查间隔">
          <el-input
            v-model="outbound_obj.setting.idle_session_check_interval"
            placeholder="必填"
          />
        </el-form-item>
      </el-col>

      <el-col
        v-if="!uif.pannel.isClient"
        :xs="24"
        :sm="12"
        :md="8"
        :lg="8"
        :xl="8"
      >
        <el-form-item label="空闲会话超时">
          <el-input
            v-model="outbound_obj.setting.idle_session_timeout"
            placeholder="必填"
          />
        </el-form-item>
      </el-col>

      <el-col
        v-if="!uif.pannel.isClient"
        :xs="24"
        :sm="12"
        :md="8"
        :lg="8"
        :xl="8"
      >
        <el-form-item label="最小空闲会话">
          <el-input
            v-model="outbound_obj.setting.min_idle_session"
            placeholder="必填"
          />
        </el-form-item>
      </el-col>
    </el-row>
  </el-form>
</template>

<script>
import { mapState, mapActions } from 'vuex'
import { v4 as uuidv4 } from 'uuid'
import { InitSetting } from '@/utils'

export default {
  name: 'Anytls',
  components: {},
  props: ['outbound_obj'],
  data() {
    return {}
  },
  created() {
    var setting = {
      users: [{ password: uuidv4() }],
      idle_session_check_interval: '30s',
      idle_session_timeout: '30s',
      min_idle_session: 0
    }
    if (this.uif.pannel.isClient) {
      setting = {
        password: uuidv4(),
        idle_session_check_interval: '30s',
        idle_session_timeout: '30s',
        min_idle_session: 0
      }
    }
    this.outbound_obj.setting = InitSetting(this.outbound_obj.setting, setting)
  },
  computed: {
    ...mapState(['uif'])
  },

  methods: {
    ...mapActions({})
  }
}
</script>
