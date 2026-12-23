<template>
  <el-form label-width="150px">
    <el-row :gutter="5">
      <el-col :xs="24" :sm="12" :md="8" :lg="8" :xl="8">
        <el-form-item :label="$translator({ cn: '网络', en: 'Network' })">
          <el-select
            v-model="outbound_obj.setting.network"
            style="width: 100%"
          >
            <el-option label="tcp" value="tcp"></el-option>
            <el-option label="udp" value="udp"></el-option>
            <el-option label="tcp+udp" value="tcp+udp"></el-option>
          </el-select>
        </el-form-item>
      </el-col>
    </el-row>
  </el-form>
</template>

<script>
import { InitSetting } from "@/utils";

export default {
  name: "direct",
  props: ["outbound_obj"],
  components: {},
  data() {
    return {};
  },
  created() {
    this.outbound_obj.setting = InitSetting(this.outbound_obj.setting, {
      network: "tcp+udp",
    });
  },
  methods: {},
};
</script>
