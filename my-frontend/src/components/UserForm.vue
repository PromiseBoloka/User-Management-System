<template>
  <div class="user-form">
    <h3>Create New User</h3>
    <form @submit.prevent="submitForm">
      <input type="email" v-model="user.email" placeholder="Email" required />
      <input type="text" v-model="user.username" placeholder="Username" required />
      <input type="text" v-model="user.firstName" placeholder="First Name" required />
      <input type="text" v-model="user.lastName" placeholder="Last Name" required />
      <input type="password" v-model="user.password" placeholder="Password" required />
      <button type="submit">Submit</button>
    </form>
    <p v-if="message">{{ message }}</p>
  </div>
</template>

<script>
import api from "../services/api";

export default {
  data() {
    return {
      user: { email: "", username: "", firstName: "", lastName: "", password: "" },
      message: "",
    };
  },
  methods: {
    async submitForm() {
      try {
        await api.createUser(this.user);
        this.message = "User created successfully!";
        this.user = { email: "", username: "", firstName: "", lastName: "", password: "" };
        this.$emit("userCreated");
      } catch (err) {
        console.error(err);
        this.message = "Failed to create user.";
      }
    },
  },
};
</script>

<style scoped>
.user-form {
  max-width: 400px;
  margin: 20px auto;
  padding: 20px;
  border: 1px solid #ddd;
  border-radius: 8px;
  background-color: #f9f9f9;
  font-family: Arial, sans-serif;
}
input, button {
  width: 100%;
  padding: 8px 10px;
  margin-bottom: 10px;
  font-size: 14px;
  box-sizing: border-box;
}
button {
  background-color: #444;
  color: #fff;
  border: none;
  cursor: pointer;
  transition: background-color 0.2s ease;
}
button:hover { background-color: #333; }
p { text-align: center; color: green; font-weight: bold; }
</style>
