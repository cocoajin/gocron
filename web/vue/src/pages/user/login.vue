<template>
    <div>
      <el-dialog
        title="用户登录"
        v-model="dialogVisible"
        :close-on-click-modal="false"
        :show-close="false"
        :close-on-press-escape="false"
        width="40%">
        <el-form ref="form" :model="form" label-width="80px"
                 :rules="formRules" @submit.prevent="submit">
          <el-form-item label="账号" prop="username" >
            <el-col :span="16">
              <el-input v-model.trim="form.username" autocomplete="username"
                        placeholder="请输入账号（也支持已设置的邮箱）">
              </el-input>
            </el-col>
          </el-form-item>
          <el-form-item label="密码" prop="password">
            <el-col :span="16">
              <el-input v-model="form.password" type="password" autocomplete="current-password" placeholder="请输入密码"></el-input>
            </el-col>
          </el-form-item>
          <el-form-item>
            <el-button type="primary" native-type="submit" :loading="submitting">登录</el-button>
          </el-form-item>
        </el-form>
      </el-dialog>
    </div>
</template>

<script>
import userService from '../../api/user'

export default {
  name: 'login',
  data () {
    return {
      form: {
        username: '',
        password: ''
      },
      formRules: {
        username: [
          {required: true, message: '请输入用户名', trigger: 'blur'}
        ],
        password: [
          {required: true, message: '请输入密码', trigger: 'blur'}
        ]
      },
      dialogVisible: true,
      submitting: false
    }
  },
  methods: {
    async submit () {
      if (this.submitting) return
      this.submitting = true
      try {
        const valid = await this.$refs.form.validate().catch(() => false)
        if (!valid) return
        await userService.login(this.form.username, this.form.password, (data) => {
          this.$store.commit('setUser', {
            token: data.token,
            uid: data.uid,
            username: data.username,
            isAdmin: data.is_admin
          })
          const {redirect} = this.$route.query
          const internal = typeof redirect === 'string' && redirect.startsWith('/') && !redirect.startsWith('//')
          this.$router.replace(internal ? redirect : '/')
        })
      } finally {
        this.submitting = false
      }
    }
  }
}
</script>
